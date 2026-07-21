CREATE TABLE channels (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	created_by TEXT NOT NULL REFERENCES users(id),
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_channels_name_unique
	ON channels (lower(name));

CREATE TABLE channel_members (
	channel_id TEXT NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	last_read_message_id TEXT,
	last_read_at TIMESTAMPTZ,
	PRIMARY KEY (channel_id, user_id)
);

CREATE INDEX idx_channel_members_user
	ON channel_members (user_id);
