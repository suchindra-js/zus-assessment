CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE menu_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id UUID NOT NULL REFERENCES categories (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    price_cents INT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_available BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    status TEXT NOT NULL DEFAULT 'received',
    total_cents INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    menu_item_id UUID NOT NULL REFERENCES menu_items (id) ON DELETE RESTRICT,
    quantity INT NOT NULL,
    unit_price_cents INT NOT NULL,
    line_total_cents INT NOT NULL
);

INSERT INTO categories (name) VALUES
    ('Coffee'),
    ('Food'),
    ('Pastries');

INSERT INTO menu_items (category_id, name, description, price_cents, is_available) VALUES
    ((SELECT id FROM categories WHERE name = 'Coffee'), 'Spanish Latte', 'Creamy espresso with condensed milk', 1450, TRUE),
    ((SELECT id FROM categories WHERE name = 'Coffee'), 'Americano', 'Double shot espresso with hot water', 950, TRUE),
    ((SELECT id FROM categories WHERE name = 'Coffee'), 'Matcha Latte', 'Ceremonial grade matcha with oat milk', 1550, FALSE),
    ((SELECT id FROM categories WHERE name = 'Food'), 'Chicken Wrap', 'Grilled chicken with garlic aioli', 1850, TRUE),
    ((SELECT id FROM categories WHERE name = 'Food'), 'Tuna Sandwich', 'Tuna mayo on toasted sourdough', 1650, TRUE),
    ((SELECT id FROM categories WHERE name = 'Pastries'), 'Croissant', 'Buttery classic croissant', 750, TRUE);
