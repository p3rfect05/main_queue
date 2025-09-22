CREATE TABLE IF NOT EXISTS messages_by_id (
    message_id  timeuuid PRIMARY KEY,
    priority    int,
    created_at  timeuuid,
    payload     text
);