CREATE TABLE accounts (
    user_id text PRIMARY KEY,
    balance bigint NOT NULL DEFAULT 0 CHECK (balance >= 0)
);

CREATE TABLE inbox (
    message_id uuid PRIMARY KEY,
    order_id uuid NOT NULL UNIQUE,
    user_id text NOT NULL,
    amount bigint NOT NULL CHECK (amount > 0),
    received_at timestamptz NOT NULL DEFAULT now(),
    processed_at timestamptz
);

CREATE INDEX pending ON inbox (received_at) WHERE processed_at IS NULL;
