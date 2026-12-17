-- Development data only. Safe to run more than once. Never run this in production.

INSERT INTO categories (name, slug) VALUES
    ('Mattresses', 'mattresses'),
    ('Pillows', 'pillows'),
    ('Bed Sheets', 'bed-sheets')
ON CONFLICT (slug) DO NOTHING;

-- Products, variants and images are inserted only when there are no products yet.
DO $$
DECLARE
    mattresses_id BIGINT;
    pillows_id    BIGINT;
    sheets_id     BIGINT;
    comfort_id    BIGINT;
    pillow_id     BIGINT;
    cotton_id     BIGINT;
    navy_120_id   BIGINT;
BEGIN
    IF EXISTS (SELECT 1 FROM products) THEN
        RAISE NOTICE 'products already exist, skipping the product seed';
        RETURN;
    END IF;

    SELECT id INTO mattresses_id FROM categories WHERE slug = 'mattresses';
    SELECT id INTO pillows_id    FROM categories WHERE slug = 'pillows';
    SELECT id INTO sheets_id     FROM categories WHERE slug = 'bed-sheets';

    -- Mattress: sizes differ in price and stock.
    INSERT INTO products (category_id, name, description, specs)
    VALUES (mattresses_id, 'Ghafwa Comfort', 'Medium-firm spring mattress',
            '{"type": "spring", "firmness": "medium"}')
    RETURNING id INTO comfort_id;

    INSERT INTO product_variants (product_id, sku, options, price_in_piasters, stock_quantity) VALUES
        (comfort_id, 'MAT-COMF-120', '{"size": "120x200", "thickness_cm": 25}',  850000, 5),
        (comfort_id, 'MAT-COMF-160', '{"size": "160x200", "thickness_cm": 25}', 1150000, 0);

    INSERT INTO product_images (product_id, url, alt_text, sort_order) VALUES
        (comfort_id, 'https://example.com/images/ghafwa-comfort.jpg', 'Ghafwa Comfort mattress', 0);

    -- Pillow: a single size.
    INSERT INTO products (category_id, name, description, specs)
    VALUES (pillows_id, 'Ghafwa Cloud Pillow', 'Soft memory-foam pillow',
            '{"fill": "memory foam", "firmness": "soft"}')
    RETURNING id INTO pillow_id;

    INSERT INTO product_variants (product_id, sku, options, price_in_piasters, stock_quantity) VALUES
        (pillow_id, 'PIL-CLOUD-STD', '{"size": "50x70"}', 45000, 20);

    INSERT INTO product_images (product_id, url, alt_text, sort_order) VALUES
        (pillow_id, 'https://example.com/images/ghafwa-cloud-pillow.jpg', 'Ghafwa Cloud Pillow', 0);

    -- Sheet: every size and color pair is its own variant, with its own SKU and stock.
    INSERT INTO products (category_id, name, description, specs)
    VALUES (sheets_id, 'Ghafwa Cotton Sheet', 'Soft cotton bed sheet',
            '{"material": "cotton", "thread_count": 300}')
    RETURNING id INTO cotton_id;

    INSERT INTO product_variants (product_id, sku, options, price_in_piasters, stock_quantity) VALUES
        (cotton_id, 'SHT-COT-120-NAVY',  '{"size": "120x200", "color": "Navy"}',   95000, 8),
        (cotton_id, 'SHT-COT-120-WHITE', '{"size": "120x200", "color": "White"}',  95000, 0),
        (cotton_id, 'SHT-COT-160-NAVY',  '{"size": "160x200", "color": "Navy"}',  120000, 4);

    SELECT id INTO navy_120_id FROM product_variants WHERE sku = 'SHT-COT-120-NAVY';

    INSERT INTO product_images (product_id, variant_id, url, alt_text, sort_order) VALUES
        (cotton_id, NULL,        'https://example.com/images/ghafwa-cotton-sheet.jpg',      'Ghafwa Cotton Sheet', 0),
        (cotton_id, navy_120_id, 'https://example.com/images/ghafwa-cotton-sheet-navy.jpg', 'Navy cotton sheet',   1);
END $$;
