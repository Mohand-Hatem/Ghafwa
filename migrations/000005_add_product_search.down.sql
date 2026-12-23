ALTER TABLE products DROP COLUMN search_text;
DROP FUNCTION normalize_search(TEXT);
DROP EXTENSION IF EXISTS pg_trgm;
