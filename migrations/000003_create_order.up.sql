CREATE TABLE orders(
    id UUID DEFAULT uuidv7() PRIMARY KEY,
    user_id UUID NOT NULL
        REFERENCES users(id),
    plan_id UUID NOT NULL
        REFERENCES plans(id),
    payment_provider_id UUID NOT NULL
        REFERENCES payment_providers(id),
    remnawave_id INT UNIQUE,
    price NUMERIC(20, 6) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    devices_supported INT NOT NULL,
    traffic_limit_gb INT,
    duration_days INT NOT NULL,
    subscription_url TEXT,
    status INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    paid_at TIMESTAMPTZ,

    CONSTRAINT orders_price_check
        CHECK (price >= 0),

    CONSTRAINT orders_devices_check
        CHECK (devices_supported > 0),

    CONSTRAINT orders_traffic_check
        CHECK (traffic_limit_gb IS NULL OR traffic_limit_gb > 0),

    CONSTRAINT orders_duration_check
        CHECK (duration_days > 0),

    CONSTRAINT orders_status_check
        CHECK (status IN (0, 1, 2, 3))
);

CREATE TABLE payments(
    id UUID DEFAULT uuidv7() PRIMARY KEY,
    order_id UUID NOT NULL
        REFERENCES orders(id),
    external_payment_id VARCHAR(255),
    payment_url TEXT,
    status INT NOT NULL DEFAULT 0,
    price NUMERIC(20, 6) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    paid_at TIMESTAMPTZ,

    CONSTRAINT payments_price_check
        CHECK (price > 0),

    CONSTRAINT payments_status_check
        CHECK (status IN (0, 1, 2, 3, 4))
);

CREATE UNIQUE INDEX payments_one_pending_per_order
    ON payments (order_id)
    WHERE status = 0;
