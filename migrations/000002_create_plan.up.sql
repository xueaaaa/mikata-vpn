CREATE TABLE payment_providers (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE payment_methods (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    provider_id UUID NOT NULL
        REFERENCES payment_providers(id),
    code VARCHAR(100) NOT NULL,
    name VARCHAR(255) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(provider_id, code)
);

CREATE TABLE plans (
    id uuid DEFAULT uuidv7() PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    devices_supported INT NOT NULL DEFAULT 1,
    traffic_limit_gb INT,
    duration_days INT NOT NULL,
    is_active BOOL NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()

    CONSTRAINT plans_devices_check CHECK (devices_supported > 0),
    CONSTRAINT plans_traffic_check CHECK (
        traffic_limit_gb IS NULL OR traffic_limit_gb > 0
        ),
    CONSTRAINT plans_duration_check CHECK (duration_days > 0)
);

CREATE TABLE plan_payment_methods (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    plan_id UUID NOT NULL
        REFERENCES plans(id) ON DELETE CASCADE,
    payment_method_id UUID NOT NULL
        REFERENCES payment_methods(id),
    price NUMERIC(20, 6) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(plan_id, payment_method_id),

    CHECK (price > 0)
);