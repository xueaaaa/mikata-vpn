CREATE TABLE users (
    id uuid DEFAULT uuidv7() PRIMARY KEY,
    telegram_id BIGINT UNIQUE NOT NULL,
    username VARCHAR(255),
    access_level INT DEFAULT 0,
    blocked BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);