-- The site is in English and Arabic, so catalog text is stored in both.
ALTER TABLE categories RENAME COLUMN name TO name_en;
ALTER TABLE categories RENAME CONSTRAINT categories_name_key TO categories_name_en_key;
ALTER TABLE categories ADD COLUMN name_ar TEXT;
-- Existing rows get the English text until someone writes the Arabic one.
UPDATE categories SET name_ar = name_en;
ALTER TABLE categories ALTER COLUMN name_ar SET NOT NULL;
ALTER TABLE categories ADD CONSTRAINT categories_name_ar_key UNIQUE (name_ar);

ALTER TABLE products RENAME COLUMN name TO name_en;
ALTER TABLE products RENAME COLUMN description TO description_en;
ALTER TABLE products ADD COLUMN name_ar TEXT;
ALTER TABLE products ADD COLUMN description_ar TEXT NOT NULL DEFAULT '';
UPDATE products SET name_ar = name_en, description_ar = description_en;
ALTER TABLE products ALTER COLUMN name_ar SET NOT NULL;
