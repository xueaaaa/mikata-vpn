ALTER TABLE plans
    ADD COLUMN is_trial BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE trials (
    user_id UUID PRIMARY KEY REFERENCES users(id),
    subscription_id UUID UNIQUE REFERENCES subscriptions(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX plans_one_active_trial
    ON plans (is_trial)
    WHERE is_trial AND is_active;