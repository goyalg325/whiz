CREATE TABLE ai_jobs (
	id TEXT PRIMARY KEY,
	type TEXT NOT NULL,
	status TEXT NOT NULL,
	channel_id TEXT NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	message_id TEXT REFERENCES messages(id) ON DELETE CASCADE,
	payload JSONB NOT NULL DEFAULT '{}'::jsonb,
	attempts INTEGER NOT NULL DEFAULT 0,
	last_error TEXT,
	available_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	locked_at TIMESTAMPTZ,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_ai_jobs_queue
	ON ai_jobs (status, available_at, created_at);

CREATE TABLE ai_suggestions (
	id TEXT PRIMARY KEY,
	channel_id TEXT NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
	trigger_message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
	source_message_id TEXT REFERENCES messages(id) ON DELETE SET NULL,
	source_channel_id TEXT REFERENCES channels(id) ON DELETE SET NULL,
	body TEXT NOT NULL,
	confidence DOUBLE PRECISION NOT NULL DEFAULT 0.65,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_ai_suggestions_trigger
	ON ai_suggestions (trigger_message_id, created_at DESC);

CREATE UNIQUE INDEX idx_ai_suggestions_trigger_source_unique
	ON ai_suggestions (trigger_message_id, COALESCE(source_message_id, ''));

CREATE TABLE channel_summaries (
	id TEXT PRIMARY KEY,
	channel_id TEXT NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	body TEXT NOT NULL,
	from_message_id TEXT REFERENCES messages(id) ON DELETE SET NULL,
	to_message_id TEXT REFERENCES messages(id) ON DELETE SET NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_channel_summaries_channel_user_created
	ON channel_summaries (channel_id, user_id, created_at DESC);
