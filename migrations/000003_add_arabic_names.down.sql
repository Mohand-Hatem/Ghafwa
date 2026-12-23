-- Drops the Arabic text.
ALTER TABLE products DROP COLUMN name_ar, DROP COLUMN description_ar;
ALTER TABLE products RENAME COLUMN name_en TO name;
ALTER TABLE products RENAME COLUMN description_en TO description;

ALTER TABLE categories DROP COLUMN name_ar;
ALTER TABLE categories RENAME CONSTRAINT categories_name_en_key TO categories_name_key;
ALTER TABLE categories RENAME COLUMN name_en TO name;
