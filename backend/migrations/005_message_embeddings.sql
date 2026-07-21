CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE message_embeddings (
	message_id TEXT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE,
	model TEXT NOT NULL,
	dimensions INTEGER NOT NULL,
	embedding JSONB NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_message_embeddings_model_dimensions
	ON message_embeddings (model, dimensions);

CREATE TABLE message_embedding_vectors (
	message_id TEXT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE,
	model TEXT NOT NULL,
	dimensions INTEGER NOT NULL,
	embedding vector(768) NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_message_embedding_vectors_model_dimensions
	ON message_embedding_vectors (model, dimensions);

CREATE INDEX idx_message_embedding_vectors_embedding
	ON message_embedding_vectors
	USING ivfflat (embedding vector_cosine_ops)
	WITH (lists = 100);
