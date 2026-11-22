CREATE TABLE users (
    ID uuid DEFAULT uuidv7() PRIMARY KEY,
    TelegramID BIGINT UNIQUE NOT NULL,
    Username VARCHAR(255),
    AccessLevel INT DEFAULT 0,
    Blocked BOOLEAN DEFAULT false,
    CreatedAt TIMESTAMPTZ NOT NULL DEFAULT now()
);