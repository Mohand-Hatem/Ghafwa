# Testing

## Where tests live

| Kind | Location | What it checks |
|---|---|---|
| Unit tests | Next to the code, as `*_test.go` (this is the Go convention) | One part: a handler with a fake store, a store against the test database, a helper. |
| End-to-end tests | `tests/e2e/` | The whole API from outside: real router, real PostgreSQL, real HTTP requests. |
| Test helpers | `tests/testdb/` | A clean test database for any test that needs one. |

Unit tests stay next to the code on purpose: they use private types (`store`, `productHandler`), and Go only allows that from the same package.

`tests/e2e/apidocs_test.go` fails when a route and the Swagger docs disagree, so adding an endpoint without running `go generate ./...` breaks the build.

## One-time setup for the database tests

1. Create the test database as the PostgreSQL admin:
   ```sql
   CREATE DATABASE ghafwa_test OWNER ghafwa_app;
   ```
2. Put its URL in `.env` (same user and password as `DATABASE_URL`, different database name):
   ```
   TEST_DATABASE_URL=postgres://ghafwa_app:<password>@localhost:5432/ghafwa_test?sslmode=disable
   ```
3. Apply the migrations to it:
   ```
   migrate -path migrations -database "<TEST_DATABASE_URL>" up
   ```

Without `TEST_DATABASE_URL`, the database tests are skipped, not failed.

The migrations create the `pg_trgm` extension. The owner of the database can do that.

Image tests use a fake storage, so they never call Cloudinary.

## Redis tests

The tests in `internal/platform/ratelimit` use a real Redis:

```
docker compose up -d      # start
docker compose down       # stop
```

Set `TEST_REDIS_URL=redis://localhost:6379/1` in `.env`. Without it, or when Redis is not running, the test that needs Redis is skipped. The rate limit rules themselves are tested with a fake and need no Redis.

## Running

```
go test ./...                       # everything
go test ./tests/e2e/...             # end-to-end only
go test -run TestStore ./internal/modules/users
go test -cover ./...                # with coverage
```

## Safety

The database tests delete all rows in every table. `tests/testdb` refuses to run unless the database name ends with `_test`, so they cannot touch the development database.

`go test ./...` runs each package in its own process at the same time, and all of them share the test database. `tests/testdb` takes a PostgreSQL advisory lock so only one test uses the database at any moment; the others wait.

## Not covered yet

- No race detector run: `-race` needs cgo, which is not installed on the development machine.
- No test of the real `Ctrl+C` signal; the graceful shutdown is tested by cancelling a context.
- No continuous integration yet.
