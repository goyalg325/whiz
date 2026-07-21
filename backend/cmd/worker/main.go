package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"whiz/backend/internal/ai"
	"whiz/backend/internal/config"
	"whiz/backend/internal/db"
	"whiz/backend/internal/jobs"
	"whiz/backend/internal/messages"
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

	jobRepo := jobs.NewRepository(pool)
	messageRepo := messages.NewRepository(pool)
	aiClient := ai.NewGeminiClient(
		cfg.GeminiAPIKey,
		cfg.GeminiBaseURL,
		cfg.GeminiModel,
		cfg.GeminiEmbeddingModel,
		cfg.GeminiEmbeddingDimensions,
	)
	aiService := ai.NewService(messageRepo, aiClient)
	processor := jobs.NewProcessor(jobRepo, aiService, nil)

	log.Println("Whiz AI worker started")
	processor.Run(ctx, cfg.WorkerPollInterval)
	return nil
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
