ALTER TABLE product_images RENAME COLUMN alt_text TO alt_text_en;
ALTER TABLE product_images ADD COLUMN alt_text_ar TEXT NOT NULL DEFAULT '';
-- Existing rows get the English text until someone writes the Arabic one.
UPDATE product_images SET alt_text_ar = alt_text_en;
-- The name of the file in the image host, needed to delete it. NULL for images added by hand.
ALTER TABLE product_images ADD COLUMN public_id TEXT;
