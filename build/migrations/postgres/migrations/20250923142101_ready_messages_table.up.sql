CREATE TABLE IF NOT EXISTS ready_messages (
    priority bigint NOT NULL,
    created_at timestamptz NOT NULL,
    message_id bigint NOT NULL
);

CREATE INDEX ON ready_messages(priority, created_at);
