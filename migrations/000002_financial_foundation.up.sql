CREATE TABLE wallets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL,
    currency CHAR(3) NOT NULL,

    balance_minor BIGINT NOT NULL DEFAULT 0
        CHECK (balance_minor >= 0),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (user_id, currency)
);

CREATE TABLE transfers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    sender_wallet_id UUID NOT NULL REFERENCES wallets(id),
    receiver_wallet_id UUID NOT NULL REFERENCES wallets(id),

    currency CHAR(3) NOT NULL,

    amount_minor BIGINT NOT NULL
        CHECK (amount_minor > 0),

    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (
            status IN (
                'pending',
                'processing',
                'completed',
                'failed',
                'cancelled'
            )
        ),

    idempotency_key TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (sender_wallet_id <> receiver_wallet_id),

    UNIQUE (sender_wallet_id, idempotency_key)
);

CREATE TABLE ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    transfer_id UUID REFERENCES transfers(id),

    wallet_id UUID NOT NULL REFERENCES wallets(id),

    currency CHAR(3) NOT NULL,

    amount_minor BIGINT NOT NULL
        CHECK (amount_minor > 0),

    direction TEXT NOT NULL
        CHECK (direction IN ('debit', 'credit')),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE outbox_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    aggregate_type TEXT NOT NULL,
    aggregate_id UUID NOT NULL,

    event_type TEXT NOT NULL,

    payload JSONB NOT NULL,

    published_at TIMESTAMPTZ NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX wallets_user_idx
    ON wallets(user_id);

CREATE INDEX transfers_sender_wallet_idx
    ON transfers(sender_wallet_id);

CREATE INDEX transfers_receiver_wallet_idx
    ON transfers(receiver_wallet_id);

CREATE INDEX ledger_entries_wallet_idx
    ON ledger_entries(wallet_id);

CREATE INDEX ledger_entries_transfer_idx
    ON ledger_entries(transfer_id);

CREATE INDEX outbox_unpublished_idx
    ON outbox_events(created_at)
    WHERE published_at IS NULL;
