ALTER TABLE orders ADD COLUMN remnawave_synced_at TIMESTAMPTZ;

UPDATE orders SET remnawave_synced_at = subscription_applied_at
WHERE subscription_applied_at IS NOT NULL;
