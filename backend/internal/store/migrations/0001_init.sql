-- 0001_init.sql: catalog, size chart, contacts and orders.

CREATE TABLE categories (
    id         BIGSERIAL PRIMARY KEY,
    slug       TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE products (
    id                BIGSERIAL PRIMARY KEY,
    category_id       BIGINT NOT NULL REFERENCES categories (id),
    slug              TEXT NOT NULL UNIQUE,
    name              TEXT NOT NULL,
    badge             TEXT NOT NULL DEFAULT '',
    weight_per_piece  TEXT NOT NULL DEFAULT '',
    pieces_per_kg     TEXT NOT NULL DEFAULT '',
    composition       TEXT NOT NULL DEFAULT '',
    package_info      TEXT NOT NULL DEFAULT '',
    description       TEXT NOT NULL DEFAULT '',
    unit              TEXT NOT NULL DEFAULT 'kg' CHECK (unit IN ('kg', 'piece')),
    price_kopecks     BIGINT NOT NULL CHECK (price_kopecks >= 0),
    availability      TEXT NOT NULL DEFAULT 'in_stock'
                      CHECK (availability IN ('in_stock', 'on_order', 'out_of_stock')),
    photo_url         TEXT NOT NULL DEFAULT '',
    is_active         BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order        INTEGER NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX products_category_sort_idx ON products (category_id, sort_order, id);

CREATE TABLE crayfish_sizes (
    id                  BIGSERIAL PRIMARY KEY,
    code                TEXT NOT NULL UNIQUE,
    length              TEXT NOT NULL,
    weight              TEXT NOT NULL,
    pieces_per_kg       TEXT NOT NULL,
    illustration_height INTEGER NOT NULL DEFAULT 60,
    sort_order          INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE contacts (
    id         BIGSERIAL PRIMARY KEY,
    kind       TEXT NOT NULL,
    label      TEXT NOT NULL,
    value      TEXT NOT NULL,
    url        TEXT NOT NULL DEFAULT '',
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_active  BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE SEQUENCE order_number_seq START WITH 1 INCREMENT BY 1;

CREATE TABLE orders (
    id                 BIGSERIAL PRIMARY KEY,
    number             TEXT NOT NULL UNIQUE,
    status             TEXT NOT NULL DEFAULT 'new'
                       CHECK (status IN ('new', 'confirmed', 'paid', 'completed', 'cancelled')),
    customer_name      TEXT NOT NULL,
    customer_phone     TEXT NOT NULL,
    customer_email     TEXT NOT NULL DEFAULT '',
    contact_method     TEXT NOT NULL DEFAULT 'phone'
                       CHECK (contact_method IN ('phone', 'whatsapp', 'telegram')),
    fulfillment_method TEXT NOT NULL CHECK (fulfillment_method IN ('delivery', 'pickup')),
    address            TEXT NOT NULL DEFAULT '',
    desired_at         TEXT NOT NULL DEFAULT '',
    comment            TEXT NOT NULL DEFAULT '',
    total_kopecks      BIGINT NOT NULL CHECK (total_kopecks >= 0),
    items_count        INTEGER NOT NULL CHECK (items_count > 0),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX orders_status_created_idx ON orders (status, created_at DESC);

CREATE TABLE order_items (
    id                 BIGSERIAL PRIMARY KEY,
    order_id           BIGINT NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    product_id         BIGINT NOT NULL REFERENCES products (id),
    product_name       TEXT NOT NULL,
    unit               TEXT NOT NULL CHECK (unit IN ('kg', 'piece')),
    price_kopecks      BIGINT NOT NULL CHECK (price_kopecks >= 0),
    quantity           INTEGER NOT NULL CHECK (quantity > 0),
    line_total_kopecks BIGINT NOT NULL CHECK (line_total_kopecks >= 0)
);

CREATE INDEX order_items_order_idx ON order_items (order_id);
