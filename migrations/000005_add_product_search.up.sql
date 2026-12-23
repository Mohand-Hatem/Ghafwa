-- pg_trgm indexes three-letter pieces, so LIKE '%word%' can use an index.
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Makes spellings that people mix up compare equal: أ إ آ -> ا, ة -> ه, ى -> ي,
-- hamza carriers -> their letter, no diacritics or tatweel, and lower case English.
CREATE FUNCTION normalize_search(input TEXT) RETURNS TEXT
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT translate(lower(regexp_replace(input, '[\u064B-\u0652\u0640\u0670]', '', 'g')),
                     'أإآٱةىؤئ', 'ااااهيوي')
$$;

-- Generated: PostgreSQL keeps it up to date on every change.
ALTER TABLE products ADD COLUMN search_text TEXT GENERATED ALWAYS AS (
    normalize_search(name_en || ' ' || name_ar || ' ' || description_en || ' ' || description_ar)
) STORED;
CREATE INDEX idx_products_search_text ON products USING gin (search_text gin_trgm_ops);
