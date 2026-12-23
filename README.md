# Ghafwa 🛏️

**Ghafwa** is the backend of an online store for mattresses and bedding, built for the Egyptian market with Go, Gin and PostgreSQL. It is a learning project that aims to be built like a real one. The frontend comes after the backend is finished.

## Status

| Done | Not built yet |
|---|---|
| Bilingual catalog (English and Arabic) with search, filters, sorting and pagination | Password reset, email verification |
| Admin: manage categories, products, variants, stock, prices and images | Orders, payments, shipping |
| Accounts: register, sign in, refresh, sign out, roles, `/me` | CI, deployment |
| Cart: add, change and remove items at current prices | |
| Input validation, one error format, request ids, structured logs, rate limit on sign in | |
| Swagger docs, unit and end-to-end tests | |

## Tech stack

| Tool | Used for |
|---|---|
| Go, Gin | Language and HTTP server |
| PostgreSQL, GORM, golang-migrate | Data, data access, SQL migrations |
| pg_trgm | Search in English and Arabic |
| Redis (Docker) | Rate limit counters |
| Cloudinary | Product images |
| golang-jwt, bcrypt | Access tokens, password hashing |
| swaggo | API docs |
| Air | Restart on change during development |

## Design

A modular monolith: each business area is one module under `internal/modules`, shared technical code is in `internal/platform`.

- [Architecture](docs/architecture.md)
- [System design diagrams](docs/system-design.md)
- [Database schema and relations](docs/database.md)
- [Testing](docs/testing.md)
- [Requirements](docs/requirements.md) (Arabic)
- Decisions: [modular monolith](docs/adr/0001-modular-monolith.md), [when to add a service layer](docs/adr/0002-service-layer-when-needed.md), [authentication](docs/adr/0003-jwt-access-token-and-refresh-cookie.md), [catalog data model](docs/adr/0004-catalog-data-model.md)

## Run it locally

You need Go 1.27, PostgreSQL, the [migrate](https://github.com/golang-migrate/migrate) CLI, and Docker if you want Redis.

1. Create a database and a user for it (as the PostgreSQL admin):
   ```sql
   CREATE USER ghafwa_app WITH PASSWORD 'choose-a-password';
   CREATE DATABASE ghafwa OWNER ghafwa_app;
   ```
2. Copy `.env.example` to `.env`, then set `DATABASE_URL`, `JWT_SECRET` (`openssl rand -hex 32`) and, for plain `http://localhost`, `COOKIE_SECURE=false`. Set `CLOUDINARY_URL` only if you want to upload images.
3. Create the tables, and optionally add sample products:
   ```
   migrate -path migrations -database "<DATABASE_URL>" up
   psql "<DATABASE_URL>" -f seeds/dev.sql
   ```
4. Start Redis. Without it the server still runs, with no rate limit.
   ```
   docker compose up -d
   ```
5. Start the server:
   ```
   go run ./cmd/api
   ```
6. Open `http://localhost:8080/swagger/index.html`.

To create an admin account:

```
go run ./cmd/createadmin
```

## API

| Method and path | What it does |
|---|---|
| `GET /health` | Is the server and its database up |
| `GET /api/v1/categories` | All categories |
| `GET /api/v1/products` | Products, with `q`, `category_id`, `size`, `min_price`, `max_price` (piasters), `sort`, `page`, `page_size` |
| `GET /api/v1/products/{id}` | One product |
| `POST /api/v1/auth/register` | New customer account |
| `POST /api/v1/auth/login` | Sign in |
| `POST /api/v1/auth/refresh` | New access token, using the refresh cookie |
| `POST /api/v1/auth/logout` | Sign out |
| `GET /api/v1/me` | The signed-in user |
| `GET /api/v1/cart` | My cart (needs sign in, like the three below) |
| `PUT /api/v1/cart/items/{variant_id}` | Set a quantity from 1 to 10 |
| `DELETE /api/v1/cart/items/{variant_id}` | Remove an item |
| `DELETE /api/v1/cart` | Empty the cart |

Admin routes need an access token. The last two columns say who may call each one.

| Method and path under `/api/v1/admin` | What it does | Admin | Assistant |
|---|---|---|---|
| `GET /products` | All products, hidden ones too | yes | yes |
| `PATCH /variants/{id}/price-stock` | Change price, add or remove stock | yes | yes |
| `POST /categories`, `PATCH /categories/{id}` | Manage categories | yes | no |
| `POST /products`, `PATCH /products/{id}` | Manage products | yes | no |
| `POST /products/{id}/variants`, `PATCH /variants/{id}` | Manage sizes and variants | yes | no |
| `POST /products/{id}/images`, `DELETE /images/{id}` | Upload and delete images | yes | no |

## Tests

```
go test ./...
```

Database and Redis tests are skipped unless they are set up: see [testing.md](docs/testing.md).

---

**Ghafwa: comfort starts here.**
