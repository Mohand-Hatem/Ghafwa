-- Development data only. Safe to run more than once. Never run this in production.
SET client_encoding = 'UTF8';

INSERT INTO categories (name_en, name_ar, slug) VALUES
    ('Mattresses', 'مراتب', 'mattresses'),
    ('Pillows', 'مخدات', 'pillows'),
    ('Bed Sheets', 'ملايات', 'bed-sheets')
ON CONFLICT (slug) DO UPDATE SET name_ar = excluded.name_ar
    WHERE categories.name_ar = categories.name_en; -- only fills a missing translation

-- Seed products created before the Arabic columns get their translation here.
UPDATE products SET name_ar = t.name_ar, description_ar = t.description_ar
FROM (VALUES
    ('Ghafwa Comfort', 'غفوة كومفورت', 'مرتبة سوست متوسطة الصلابة'),
    ('Ghafwa Cloud Pillow', 'مخدة غفوة كلاود', 'مخدة ميموري فوم ناعمة'),
    ('Ghafwa Cotton Sheet', 'ملاية غفوة القطن', 'ملاية قطن ناعمة')
) AS t (name_en, name_ar, description_ar)
WHERE products.name_en = t.name_en AND products.name_ar = products.name_en;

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
    INSERT INTO products (category_id, name_en, name_ar, description_en, description_ar, specs)
    VALUES (mattresses_id, 'Ghafwa Comfort', 'غفوة كومفورت',
            'Medium-firm spring mattress', 'مرتبة سوست متوسطة الصلابة',
            '{"type": "pocket_spring", "firmness": "medium", "warranty_years": 10}')
    RETURNING id INTO comfort_id;

    INSERT INTO product_variants (product_id, sku, options, price_in_piasters, stock_quantity) VALUES
        (comfort_id, 'MAT-COMF-120', '{"size": "120x200", "height_cm": 25}',  850000, 5),
        (comfort_id, 'MAT-COMF-160', '{"size": "160x200", "height_cm": 25}', 1150000, 0);

    INSERT INTO product_images (product_id, url, alt_text_en, sort_order) VALUES
        (comfort_id, 'https://example.com/images/ghafwa-comfort.jpg', 'Ghafwa Comfort mattress', 0);

    -- Pillow: a single size.
    INSERT INTO products (category_id, name_en, name_ar, description_en, description_ar, specs)
    VALUES (pillows_id, 'Ghafwa Cloud Pillow', 'مخدة غفوة كلاود',
            'Soft memory-foam pillow', 'مخدة ميموري فوم ناعمة',
            '{"filling": "memory_foam"}')
    RETURNING id INTO pillow_id;

    INSERT INTO product_variants (product_id, sku, options, price_in_piasters, stock_quantity) VALUES
        (pillow_id, 'PIL-CLOUD-STD', '{"size": "50x70", "firmness": "soft"}', 45000, 20);

    INSERT INTO product_images (product_id, url, alt_text_en, sort_order) VALUES
        (pillow_id, 'https://example.com/images/ghafwa-cloud-pillow.jpg', 'Ghafwa Cloud Pillow', 0);

    -- Sheet: every size and color pair is its own variant, with its own SKU and stock.
    INSERT INTO products (category_id, name_en, name_ar, description_en, description_ar, specs)
    VALUES (sheets_id, 'Ghafwa Cotton Sheet', 'ملاية غفوة القطن',
            'Soft cotton bed sheet', 'ملاية قطن ناعمة',
            '{"material": "cotton", "thread_count": 300}')
    RETURNING id INTO cotton_id;

    INSERT INTO product_variants (product_id, sku, options, price_in_piasters, stock_quantity) VALUES
        (cotton_id, 'SHT-COT-120-NAVY',  '{"size": "120x200", "color": "navy"}',   95000, 8),
        (cotton_id, 'SHT-COT-120-WHITE', '{"size": "120x200", "color": "white"}',  95000, 0),
        (cotton_id, 'SHT-COT-160-NAVY',  '{"size": "160x200", "color": "navy"}',  120000, 4);

    SELECT id INTO navy_120_id FROM product_variants WHERE sku = 'SHT-COT-120-NAVY';

    INSERT INTO product_images (product_id, variant_id, url, alt_text_en, sort_order) VALUES
        (cotton_id, NULL,        'https://example.com/images/ghafwa-cotton-sheet.jpg',      'Ghafwa Cotton Sheet', 0),
        (cotton_id, navy_120_id, 'https://example.com/images/ghafwa-cotton-sheet-navy.jpg', 'Navy cotton sheet',   1);
    UPDATE product_images SET alt_text_ar = t.alt_text_ar
    FROM (VALUES
        ('Ghafwa Comfort mattress', 'مرتبة غفوة كومفورت'),
        ('Ghafwa Cloud Pillow', 'مخدة غفوة كلاود'),
        ('Ghafwa Cotton Sheet', 'ملاية غفوة القطن'),
        ('Navy cotton sheet', 'ملاية قطن كحلي')
    ) AS t (alt_text_en, alt_text_ar)
    WHERE product_images.alt_text_en = t.alt_text_en;
END $$;
