CREATE UNIQUE INDEX orders_one_pending_per_option
    ON orders (user_id, plan_id, payment_provider_id, subscription_id)
    NULLS NOT DISTINCT
    WHERE status = 0;
