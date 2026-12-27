-- 0002_seed.sql: initial catalog content.
-- Prices, weights and contacts below are placeholders from the approved preview
-- and must be confirmed by the customer before production use (TODO).

INSERT INTO categories (id, slug, name, sort_order) VALUES
    (1, 'live', 'Живые раки', 1),
    (2, 'boiled', 'Варёные раки', 2),
    (3, 'bouquets', 'Букеты и подарки', 3);
SELECT setval(pg_get_serial_sequence('categories', 'id'), (SELECT max(id) FROM categories));

INSERT INTO products (
    id, category_id, slug, name, badge, weight_per_piece, pieces_per_kg,
    composition, package_info, description, unit, price_kopecks, availability,
    photo_url, sort_order
) VALUES
    -- Live crayfish: prices and weights are TODO placeholders.
    (1, 1, 'zhivye-raki-s', 'Живые раки S', 'S · 8–10 см', '20–40 г', 'до 30 шт.', '', '', '', 'kg', 300000, 'in_stock', '/img/card-live.jpg', 10),
    (2, 1, 'zhivye-raki-m', 'Живые раки M', 'M · 10–12 см', '40–60 г', '16–25 шт.', '', '', '', 'kg', 400000, 'in_stock', '/img/card-live.jpg', 20),
    (3, 1, 'zhivye-raki-l', 'Живые раки L', 'L · 12–14 см', '60–80 г', '12–16 шт.', '', '', '', 'kg', 450000, 'in_stock', '/img/card-live.jpg', 30),
    (4, 1, 'zhivye-raki-xl', 'Живые раки XL', 'XL · 14–16 см', '80–120 г', '9–12 шт.', '', '', '', 'kg', 500000, 'in_stock', '/img/card-live.jpg', 40),
    (5, 1, 'zhivye-raki-xxl', 'Живые раки XXL', 'XXL · 16–18 см', '120–200 г', '6–9 шт.', '', '', '', 'kg', 550000, 'in_stock', '/img/card-live.jpg', 50),
    -- Spice card lives inside the live crayfish section (TODO: confirm price/pack).
    (6, 1, 'spetsiya-dlya-varki', 'Специя для варки раков', 'Специя · для варки', '', '', 'Специя для варки раков', '1 упаковка', 'Добавьте в воду при варке — аромат и вкус.', 'piece', 20000, 'in_stock', '/img/cook-photo.jpg', 60),
    -- Boiled crayfish: prices and weights are TODO placeholders.
    (7, 2, 'varenye-raki-s', 'Варёные раки S', 'S · 8–10 см', '20–40 г', 'до 30 шт.', '', '', '', 'kg', 350000, 'in_stock', '/img/card-boiled.jpg', 10),
    (8, 2, 'varenye-raki-m', 'Варёные раки M', 'M · 10–12 см', '40–60 г', '16–25 шт.', '', '', '', 'kg', 450000, 'in_stock', '/img/card-boiled.jpg', 20),
    (9, 2, 'varenye-raki-l', 'Варёные раки L', 'L · 12–14 см', '60–80 г', '12–16 шт.', '', '', '', 'kg', 500000, 'in_stock', '/img/card-boiled.jpg', 30),
    (10, 2, 'varenye-raki-xl', 'Варёные раки XL', 'XL · 14–16 см', '80–120 г', '9–12 шт.', '', '', '', 'kg', 550000, 'in_stock', '/img/card-boiled.jpg', 40),
    (11, 2, 'varenye-raki-xxl', 'Варёные раки XXL', 'XXL · 16–18 см', '120–200 г', '6–9 шт.', '', '', '', 'kg', 600000, 'in_stock', '/img/card-boiled.jpg', 50),
    -- Bouquets: prices from the customer's VK (see site-preview/SLOTS.md).
    (12, 3, 'buket-0-5-kg', 'Букет из 0,5 кг раков', 'Букет · 0,5 кг', '', '', 'раки, лимон, розмарин', '0,5 кг', '', 'piece', 315000, 'on_order', '/img/card-bouquet-1.jpg', 10),
    (13, 3, 'buket-1-kg', 'Букет из 1 кг раков', 'Букет · 1 кг', '', '', 'раки, лимон, розмарин', '1 кг', '', 'piece', 485000, 'on_order', '/img/card-bouquet-2.jpg', 20),
    (14, 3, 'buket-s-pivom', 'Букет из раков и пенного', 'Букет · с пивом', '', '', 'раки, пиво, лимон, розмарин', 'пиво Spaten', '', 'piece', 495000, 'on_order', '/img/card-bouquet-4.jpg', 30),
    (15, 3, 'buket-2-kg', 'Букет из 2 кг раков', 'Букет · 2 кг', '', '', 'раки, лимон, розмарин', '2 кг', '', 'piece', 850000, 'on_order', '/img/card-bouquet-3.jpg', 40),
    (16, 3, 'korzina-s-moreproduktami', 'Корзина с морепродуктами', 'Корзина', '', '', 'раки, креветки, лимон', 'плетёная корзина', '', 'piece', 1800000, 'on_order', '/img/card-bouquet-5.jpg', 50);
SELECT setval(pg_get_serial_sequence('products', 'id'), (SELECT max(id) FROM products));

INSERT INTO crayfish_sizes (code, length, weight, pieces_per_kg, illustration_height, sort_order) VALUES
    ('S',   '8–10 см',  '20–40 г',   'до 30 шт. в 1 кг', 56,  10),
    ('M',   '10–12 см', '40–60 г',   '16–25 шт.',        72,  20),
    ('L',   '12–14 см', '60–80 г',   '12–16 шт.',        88,  30),
    ('XL',  '14–16 см', '80–120 г',  '9–12 шт.',         104, 40),
    ('XXL', '16–18 см', '120–200 г', '6–9 шт.',          120, 50);

-- Contact channels are TODO placeholders until the customer confirms them.
INSERT INTO contacts (kind, label, value, url, sort_order) VALUES
    ('phone',    'Телефон', '+7 913 000-00-00', 'tel:+79130000000', 10),
    ('whatsapp', 'WhatsApp', 'WhatsApp', '#', 20),
    ('telegram', 'Telegram', 'Telegram', '#', 30),
    ('address',  'Город', 'Новосибирск', '', 40);
