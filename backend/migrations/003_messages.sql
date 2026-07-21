CREATE TABLE messages (
	id TEXT PRIMARY KEY,
	channel_id TEXT NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
	user_id TEXT NOT NULL REFERENCES users(id),
	parent_message_id TEXT REFERENCES messages(id),
	body TEXT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE channel_members
	ADD CONSTRAINT fk_channel_members_last_read_message
	FOREIGN KEY (last_read_message_id) REFERENCES messages(id);

CREATE INDEX idx_messages_channel_created
	ON messages (channel_id, created_at DESC);

CREATE INDEX idx_messages_parent
	ON messages (parent_message_id, created_at ASC)
	WHERE parent_message_id IS NOT NULL;

CREATE INDEX idx_messages_user_created
	ON messages (user_id, created_at DESC);
