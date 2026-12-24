ALTER TABLE orders
    ADD COLUMN remnawave_id INT UNIQUE,
    ADD COLUMN subscription_url TEXT;

-- The old schema can store each Remnawave ID on only one order.
WITH original_orders AS (
    SELECT DISTINCT ON (subscription_id) id, subscription_id
    FROM orders
    WHERE subscription_id IS NOT NULL
    ORDER BY subscription_id, (id = subscription_id) DESC, subscription_applied_at, created_at, id
)
UPDATE orders o
SET remnawave_id = s.remnawave_id,
    subscription_url = s.subscription_url
FROM original_orders original
JOIN subscriptions s ON s.id = original.subscription_id
WHERE o.id = original.id;

ALTER TABLE orders DROP COLUMN subscription_applied_at, DROP COLUMN subscription_id;

DROP TABLE subscriptions;
