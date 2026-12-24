CREATE TABLE subscriptions(
    id UUID DEFAULT uuidv7() PRIMARY KEY,
    user_id UUID NOT NULL
        REFERENCES users(id),
    plan_id UUID NOT NULL
        REFERENCES plans(id),
    remnawave_id INT UNIQUE,
    subscription_url TEXT,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    UNIQUE (user_id, id)
);

ALTER TABLE orders
    ADD COLUMN subscription_id UUID,
    ADD COLUMN subscription_applied_at TIMESTAMPTZ,
    ADD CONSTRAINT orders_subscription_fkey
        FOREIGN KEY (user_id, subscription_id) REFERENCES subscriptions(user_id, id),
    ADD CONSTRAINT orders_subscription_applied_check
        CHECK (subscription_applied_at IS NULL OR (subscription_id IS NOT NULL AND paid_at IS NOT NULL));

INSERT INTO subscriptions (id, user_id, plan_id, remnawave_id, subscription_url, expires_at, created_at)
SELECT id, user_id, plan_id, remnawave_id, subscription_url,
       paid_at + duration_days * INTERVAL '24 hours', COALESCE(paid_at, created_at, now())
FROM orders
WHERE remnawave_id IS NOT NULL OR subscription_url IS NOT NULL;

UPDATE orders
SET subscription_id = id,
    subscription_applied_at = CASE WHEN subscription_url IS NOT NULL THEN paid_at END
WHERE remnawave_id IS NOT NULL OR subscription_url IS NOT NULL;

ALTER TABLE orders DROP COLUMN remnawave_id, DROP COLUMN subscription_url;

CREATE INDEX orders_subscription_id_idx ON orders (subscription_id);
