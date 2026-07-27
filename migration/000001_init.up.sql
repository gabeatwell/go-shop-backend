CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE products (
    id          UUID PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT,
    slug        TEXT UNIQUE NOT NULL,
    active      BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL
);

CREATE TABLE product_variants (
    id          UUID PRIMARY KEY,
    product_id  UUID NOT NULL REFERENCES products(id),
    sku         TEXT UNIQUE NOT NULL,
    price       NUMERIC(12,2) NOT NULL,
    currency    CHAR(3) NOT NULL DEFAULT 'USD',
    attributes  JSONB NOT NULL DEFAULT '{}',
    active      BOOLEAN NOT NULL DEFAULT true
);

CREATE TABLE inventory (
    variant_id  UUID PRIMARY KEY REFERENCES product_variants(id),
    available   INT NOT NULL DEFAULT 0,
    reserved    INT NOT NULL DEFAULT 0
);

CREATE TABLE orders (
    id           UUID PRIMARY KEY,
    user_id      UUID NOT NULL,
    status       TEXT NOT NULL,
    total_amount NUMERIC(12,2) NOT NULL,
    currency     CHAR(3) NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL
);

-- Add order_items, users, carts, etc.