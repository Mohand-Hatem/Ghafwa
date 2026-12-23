-- Drops the Arabic alt text, and forgets which files in the image host belong to which rows.
ALTER TABLE product_images DROP COLUMN public_id, DROP COLUMN alt_text_ar;
ALTER TABLE product_images RENAME COLUMN alt_text_en TO alt_text;
