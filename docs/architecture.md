# Architecture

Ghafwa is a modular monolith: one Go application, deployed as one unit, split inside into modules with clear boundaries. The reasoning is in [ADR 0001](adr/0001-modular-monolith.md).

## Layout

```
cmd/api/main.go          Entry point. Loads config, connects to the database, starts the server.

internal/
  app/                   Builds the HTTP router and mounts every module under /api/v1.
  platform/              Shared technical code. Knows nothing about the shop.
    config/              Settings from environment variables and an optional .env file.
    database/            PostgreSQL connection pool (GORM) with a startup ping.
    server/              Graceful shutdown and the /health endpoint.
    httpx/               Shared HTTP helpers: the common error response, input validation errors, and the middleware (request id, access log, panic recovery).
    logging/             Builds the slog logger (JSON in production, text in development) and adds the request id to log lines.
  modules/               Business modules, one package each.
    catalog/             Categories, products, variants, images.

tests/
  e2e/                   End-to-end API tests and the Swagger docs check.
  testdb/                Clean test database helper.

migrations/              SQL schema changes (golang-migrate), numbered and reversible.
seeds/                   Development data. Never run in production.
docs/                    Requirements, architecture, decisions.
```

## Rules

1. A module exposes only `New(...)` and `RegisterRoutes(...)`. Everything else is unexported.
2. A module owns its tables. No other module queries them; it asks the owner through an interface.
3. Dependencies point one way: `cmd` -> `app` -> `modules` -> `platform`. `platform` never imports a module, and modules never import `app`.
4. A module is a single Go package. A `service` layer is added only when a module has a business rule, logic across several stores, or a transaction ([ADR 0002](adr/0002-service-layer-when-needed.md)). The catalog has none yet.

Rules 2 and 3 are conventions, not compiler errors. They are checked in code review and with `go list` (see "Checking the boundaries").

## Request flow

`GET /api/v1/categories`

0. Three middleware run first, in this order: `RequestID` (the id exists before anything logs), `AccessLog` (writes one line when the request ends, with the route pattern and never the query string), `Recovery` (turns a panic into the standard 500). `AccessLog` sits outside `Recovery` so it still records that 500.
   `RequestID` also stores the id in the request `context.Context`. A slog handler (`logging.WithRequestID`) adds `request_id` to every line logged with that context, and the GORM logger (`database/logger.go`) passes the context to slog, so a failed or slow query carries the id of its request. Code that logs must use the `...Context` methods (`slog.ErrorContext(ctx, ...)`).
1. `app.NewRouter` routes the request to the catalog module.
2. `categoryHandler` reads the request and calls `categoryLister` (an interface).
3. `store` runs the query with GORM, passing the request context.
4. The handler returns JSON. A store error is logged and the client gets a generic `500`.

## Data

- PostgreSQL is the only datastore. Prices are integers in piasters.
- The schema changes only through numbered migrations. An applied migration is never edited; a new one is added.
- Product specs and variant options are `JSONB`, validated in Go per category.

## Testing

- Handlers are tested with fakes through small interfaces. No database needed.
- Stores are tested against a separate `ghafwa_test` database. The test helper refuses to run unless the database name ends with `_test`, because it empties the tables. Without `TEST_DATABASE_URL` these tests are skipped.
- `tests/e2e` exercises the whole API like a client would, and checks that the Swagger docs match the routes.

See [testing.md](testing.md) for setup and commands.

## API documentation

The API is documented with OpenAPI (Swagger 2.0) comments written above each handler (`@Summary`, `@Param`, `@Success`, `@Router`...). `swag` turns them into `docs/swagger/` (generated, never edited by hand).

- Swagger UI: `http://localhost:8080/swagger/index.html`
- Spec for Postman or Apidog: `http://localhost:8080/swagger/doc.json`, or the file `docs/swagger/swagger.json`

Whenever an endpoint or a response shape changes, update its comments and run:

```
go install github.com/swaggo/swag/cmd/swag@latest   # once
go generate ./...
```

The docs are public. Before production we decide whether to close or protect them.

## Adding a module

1. Create `internal/modules/<name>/` with a `module.go` that has `New` and `RegisterRoutes`.
2. Add its tables in a new migration.
3. Create it in `internal/app/router.go` and call `RegisterRoutes` on the `/api/v1` group.
4. Document its handlers with `@` comments and run `go generate ./...`.

## Checking the boundaries

```
go list -f '{{.ImportPath}} {{.Imports}}' ./internal/platform/... | grep internal/modules
```
This must print nothing.

## Known limitations

- No authentication, orders or payments yet.
- `-race` is not run in development (it needs cgo, which is not installed on the development machine).
- The catalog is read-only: there are no endpoints to create or edit products yet, and no search or sorting. Products are paginated and can be filtered by category.
- Image URLs are placeholders until image upload (Cloudinary) is added.
