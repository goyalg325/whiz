package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"whiz/backend/internal/ai"
	"whiz/backend/internal/api"
	"whiz/backend/internal/auth"
	"whiz/backend/internal/channels"
	"whiz/backend/internal/config"
	"whiz/backend/internal/db"
	"whiz/backend/internal/jobs"
	"whiz/backend/internal/messages"
	"whiz/backend/internal/users"
	"whiz/backend/internal/websocket"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if cfg.AutoMigrate {
		if err := db.RunMigrations(ctx, pool, migrationsDir()); err != nil {
			return err
		}
	}

	userRepo := users.NewRepository(pool)
	userService := users.NewService(userRepo)
	tokenManager := auth.NewTokenManager(cfg.JWTSecret, auth.DefaultTokenTTL())
	authService := auth.NewService(userService, tokenManager)
	authHandler := auth.NewHandler(authService)
	authMiddleware := auth.NewMiddleware(tokenManager)

	channelRepo := channels.NewRepository(pool)
	hub := websocket.NewHub()
	channelService := channels.NewService(channelRepo, hub)
	channelHandler := channels.NewHandler(channelService)

	jobRepo := jobs.NewRepository(pool)
	messageRepo := messages.NewRepository(pool)
	messageService := messages.NewService(messageRepo, channelService, jobRepo, hub)
	messageHandler := messages.NewHandler(messageService)
	wsHandler := websocket.NewHandler(hub, authMiddleware, channelService)

	if cfg.EmbeddedWorker {
		aiClient := ai.NewGeminiClient(
			cfg.GeminiAPIKey,
			cfg.GeminiBaseURL,
			cfg.GeminiModel,
			cfg.GeminiEmbeddingModel,
			cfg.GeminiEmbeddingDimensions,
		)
		aiService := ai.NewService(messageRepo, aiClient)
		processor := jobs.NewProcessor(jobRepo, aiService, hub)
		go processor.Run(ctx, cfg.WorkerPollInterval)
		log.Println("embedded AI worker started")
	}

	router := api.NewRouter(api.RouterDeps{
		AuthMiddleware:   authMiddleware,
		AuthHandler:      authHandler,
		ChannelsHandler:  channelHandler,
		MessagesHandler:  messageHandler,
		WebSocketHandler: wsHandler,
	})

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("Whiz backend listening on http://localhost:%s", cfg.Port)
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func migrationsDir() string {
	candidates := []string{
		"migrations",
		filepath.Join("backend", "migrations"),
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return "migrations"
}
