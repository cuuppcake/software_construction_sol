CREATE TABLE orders (
    id uuid PRIMARY KEY,
    user_id text NOT NULL,
    amount bigint NOT NULL CHECK (amount > 0),
    description text NOT NULL,
    status text NOT NULL CHECK (status IN ('NEW', 'FINISHED', 'CANCELLED')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX user_orders ON orders (user_id, created_at DESC, id);
