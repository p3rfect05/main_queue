CREATE TABLE IF NOT EXISTS priority_mq.messages_by_id (
    message_id  uuid PRIMARY KEY,
    priority    int,
    created_at  timestamp,
    payload     text
);