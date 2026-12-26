CREATE TABLE notifications (
    id UUID DEFAULT uuidv7() PRIMARY KEY,
    type INT NOT NULL DEFAULT 0,
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    send_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE notification_recipients (
    notification_id UUID NOT NULL REFERENCES notifications(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    sent_at TIMESTAMPTZ,
    PRIMARY KEY (notification_id, user_id)
);