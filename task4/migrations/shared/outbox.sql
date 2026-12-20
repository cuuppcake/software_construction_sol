CREATE TABLE outbox (
    message_id uuid PRIMARY KEY,
    order_id uuid NOT NULL UNIQUE,
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    sent_at timestamptz
);

CREATE INDEX unsent ON outbox (created_at) WHERE sent_at IS NULL;
