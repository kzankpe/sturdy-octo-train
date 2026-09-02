CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    email VARCHAR(320) NOT NULL,
    phone VARCHAR(32),

    password_hash TEXT NOT NULL,

    status VARCHAR(32) NOT NULL DEFAULT 'active',

    email_verified_at TIMESTAMPTZ,
    phone_verified_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT users_status_check
        CHECK (
            status IN (
                'active',
                'suspended',
                'locked',
                'deleted'
            )
        )
);
