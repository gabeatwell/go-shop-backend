CREATE TABLE inventory (
    variant_id   UUID PRIMARY KEY REFERENCES product_variants(id),
    available    INT NOT NULL DEFAULT 0 CHECK (available >= 0),
    reserved     INT NOT NULL DEFAULT 0 CHECK (reserved >= 0),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Optional but recommended: explicit reservation records (better audit + expiry)
CREATE TABLE inventory_reservations (
    id           UUID PRIMARY KEY,
    variant_id   UUID NOT NULL REFERENCES product_variants(id),
    quantity     INT NOT NULL CHECK (quantity > 0),
    cart_id      UUID,                    -- or order_id later
    user_id      UUID,
    status       TEXT NOT NULL DEFAULT 'active', -- active | confirmed | released | expired
    expires_at   TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_reservations_expires ON inventory_reservations (expires_at)
    WHERE status = 'active';