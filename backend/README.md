# Whiz

Whiz is a public-channel team messaging app with real-time WebSocket delivery and an async AI context layer.

## What is included

- Go backend API and WebSocket server
- React + Tailwind frontend
- Auth with salted password hashing and HMAC JWT access tokens
- Public channels with join-based membership
- Top-level messages and threaded replies
- WebSocket channel subscriptions for live `message.created` and AI events
- PostgreSQL-backed async AI jobs
- Gemini embeddings over message history with semantic retrieval
- pgvector-backed nearest-neighbor search for message embeddings
- Context suggestions over retrieved channel history
- Unread channel summaries
- SQL migrations

## Requirements

- Go 1.26+
- Node.js 20+
- PostgreSQL 16+ with pgvector installed
- Gemini API key for AI context suggestions and summaries

## Setup

1. Install PostgreSQL locally.
2. Create a database and user. If your PostgreSQL port is not `5432`, change the port in `DATABASE_URL`.

```sql
CREATE DATABASE whiz;
CREATE USER whiz_user WITH PASSWORD 'whiz_password';
ALTER DATABASE whiz OWNER TO whiz_user;
GRANT ALL PRIVILEGES ON DATABASE whiz TO whiz_user;
\c whiz
ALTER SCHEMA public OWNER TO whiz_user;
GRANT ALL ON SCHEMA public TO whiz_user;
CREATE EXTENSION IF NOT EXISTS vector;
```

If `CREATE EXTENSION vector` fails, pgvector is not installed for your PostgreSQL server yet.
Install pgvector for your PostgreSQL version first, then run the command again.

3. Configure backend.

In the `backend` folder:

```powershell
copy .env.example .env
```

Edit `.env`:

```env
PORT=8080
DATABASE_URL=postgres://whiz_user:whiz_password@localhost:5432/whiz
JWT_SECRET=replace-with-a-long-random-secret
GEMINI_API_KEY=your-gemini-api-key
GEMINI_BASE_URL=https://generativelanguage.googleapis.com/v1beta
GEMINI_MODEL=gemini-2.5-flash
GEMINI_EMBEDDING_MODEL=gemini-embedding-2
GEMINI_EMBEDDING_DIMENSIONS=768
AUTO_MIGRATE=true
EMBEDDED_WORKER=true
WORKER_POLL_INTERVAL=3s
```

If `GEMINI_API_KEY` is empty, the core chat backend still works, but AI context suggestions and summaries will clearly report that Gemini is unavailable instead of generating local rule-based answers.
For the full semantic retrieval pipeline, pgvector must be enabled in the `whiz` database before migrations run.

4. Run backend.

In the `backend` folder:

```powershell
go mod tidy
go run ./cmd/server
```

Health check:

```powershell
curl http://localhost:8080/healthz
```

5. Configure frontend.

In the `frontend` folder:

```powershell
copy .env.example .env
npm install
npm run dev
```

Open:

```text
http://localhost:5173
```

## Demo Flow

1. Register user A.
2. Create a channel, for example `team`.
3. Send: `I am going on vacation from Monday to Friday.`
4. Logout.
5. Register user B.
6. Join the `team` channel.
7. Send: `Should I schedule a full team meeting this Wednesday?`
8. Wait a few seconds.
9. The AI context suggestion should appear on that message. With `GEMINI_API_KEY` set, this uses Gemini embeddings plus Gemini Flash reasoning.
10. Click `Summarize` to test channel summary generation.

## API summary

Auth:

- `POST /auth/register`
- `POST /auth/login`
- `GET /me`

Channels:

- `GET /channels`
- `POST /channels`
- `POST /channels/{channelID}/join`

Messages:

- `GET /channels/{channelID}/messages`
- `POST /channels/{channelID}/messages`
- `GET /channels/{channelID}/messages/{messageID}/replies`
- `GET /channels/{channelID}/messages/{messageID}/suggestions`
- `POST /channels/{channelID}/messages/{messageID}/suggestions`

Summaries:

- `POST /channels/{channelID}/summaries`
- `GET /channels/{channelID}/summaries/latest`

Realtime:

- `GET /ws?token=<access_token>`

After connecting, subscribe to a channel:

```json
{
  "type": "channel.subscribe",
  "channel_id": "channel-id"
}
```

## Design notes

The backend is a modular monolith. REST handles durable writes and history reads, WebSockets handle low-latency event delivery, and AI jobs run asynchronously so LLM latency or failures never block the core chat path.

AI flow:

1. Every new message is stored in PostgreSQL.
2. The worker creates a Gemini embedding for that message and stores it in `message_embeddings`.
3. The same vector is stored in `message_embedding_vectors` for pgvector indexed nearest-neighbor search.
4. For context-sensitive messages, the worker embeds the new message as a query, retrieves similar prior messages from channels the user has joined, and asks Gemini Flash whether any retrieved context should be surfaced.
5. Summaries are separate async jobs and never block normal messaging.
6. If Gemini is not configured or the AI request fails, the app stores an explicit "AI unavailable" result instead of producing a local rule-based answer.

## Useful Checks

```powershell
go test ./...
go vet ./...
go build ./cmd/server ./cmd/worker
```
