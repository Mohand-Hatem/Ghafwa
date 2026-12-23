# Database schema

PostgreSQL. The SQL files in [`migrations/`](../migrations) are the source of truth: when a migration changes the schema, update this page in the same change.

## Diagram

```mermaid
erDiagram
    categories ||--o{ products : "groups"
    products ||--o{ product_variants : "comes in"
    products ||--o{ product_images : "has"
    product_variants |o--o{ product_images : "may own"
    users ||--o{ refresh_tokens : "signs in with"
    users ||--o{ cart_items : "has in cart"
    product_variants ||--o{ cart_items : "is in"

    categories {
        bigint id PK
        text name_en UK
        text name_ar UK
        text slug UK
        text image_url "optional"
        timestamptz created_at
    }

    products {
        bigint id PK
        bigint category_id FK
        text name_en
        text name_ar
        text description_en
        text description_ar
        jsonb specs "depends on the category"
        text search_text "generated, normalized names and descriptions"
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
    }

    product_variants {
        bigint id PK
        bigint product_id FK
        text sku UK
        jsonb options "size, thickness, color"
        bigint price_in_piasters
        integer stock_quantity
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
    }

    product_images {
        bigint id PK
        bigint product_id FK
        bigint variant_id FK "optional"
        text url
        text alt_text_en
        text alt_text_ar
        text public_id "file in Cloudinary, optional"
        integer sort_order
        timestamptz created_at
    }

    cart_items {
        bigint user_id PK, FK
        bigint variant_id PK, FK
        integer quantity "1 to 10"
        timestamptz created_at
        timestamptz updated_at
    }

    users {
        bigint id PK
        text name
        text email UK "lower case"
        text password_hash "bcrypt"
        text role "customer, assistant, admin"
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
    }

    refresh_tokens {
        bigint id PK
        bigint user_id FK
        text token_hash UK "SHA-256"
        timestamptz expires_at
        timestamptz revoked_at "empty while usable"
        timestamptz created_at
    }
```

## How to read it

| Symbol | Meaning |
|---|---|
| `\|\|` | exactly one |
| `\|o` | zero or one |
| `o{` | zero or many |
| `PK` / `FK` / `UK` | primary key / foreign key / unique |

So `categories ||--o{ products` reads: a product belongs to exactly one category, and a category has any number of products.

## Relations

| From | To | Type | On delete |
|---|---|---|---|
| `products.category_id` | `categories.id` | many to one | **Restrict**: a category with products cannot be deleted |
| `product_variants.product_id` | `products.id` | many to one | Cascade |
| `product_images.product_id` | `products.id` | many to one | Cascade |
| `product_images (variant_id, product_id)` | `product_variants (id, product_id)` | many to one, optional | Cascade |
| `refresh_tokens.user_id` | `users.id` | many to one | Cascade |
| `cart_items.user_id` | `users.id` | many to one | Cascade |
| `cart_items.variant_id` | `product_variants.id` | many to one | Cascade |

The image to variant key has two columns on purpose: an image cannot point to a variant of a different product. An image with no `variant_id` belongs to the whole product.

## Rules the database enforces

| Table | Rule |
|---|---|
| `product_variants` | `price_in_piasters >= 0`, `stock_quantity >= 0` |
| `product_variants` | `(product_id, options)` is unique: no two variants of a product with the same options |
| `products`, `product_variants` | `specs` and `options` must be JSON objects |
| `users` | `email` is unique and stored in lower case |
| `users` | `role` is `customer`, `assistant` or `admin` |
| `cart_items` | one row per user and variant, `quantity` from 1 to 10 |

Text that customers read is stored twice, in `_en` and `_ar` columns. Image files live in Cloudinary; the table keeps their address and `public_id`.

`normalize_search()` (migration 5) makes `أ إ آ`, `ة`/`ه`, `ى`/`ي` and English case compare equal. The same function is applied to the search words.

## Modules and tables

| Module | Tables |
|---|---|
| `catalog` | `categories`, `products`, `product_variants`, `product_images` |
| `users` | `users`, `refresh_tokens` |
| `cart` | `cart_items` |

`cart_items` connects users to product variants. It has no price: the price is read from the variant each time. Orders will store their own copy.

## Indexes

Primary keys and unique columns are indexed by PostgreSQL. Added by hand: `products (category_id)`, `product_variants (product_id)`, `product_images (product_id)`, a trigram (GIN) index on `products (search_text)`, `refresh_tokens (user_id)`.
