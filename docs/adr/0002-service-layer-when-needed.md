# ADR 0002: Add a service layer only when a module has business rules

Status: accepted

## Context

A module has an HTTP handler and a store (GORM). The catalog only reads data: the handler binds the query, calls the store and returns JSON, and there is no decision in between. Later modules are different. Checkout must check that a variant is active, check stock, snapshot the price, and decrement stock and create the order in one transaction. Registration must reject a duplicate email and hash the password.

## Decision

A module gets a `service` only when it has at least one of:

- a business rule that is not plain validation of the request,
- logic that spans more than one store,
- a database transaction that must wrap several steps.

Otherwise the handler calls the store through a small interface defined next to the handler, as the catalog does today.

When a service exists it does not import `gin` or return HTTP concepts. It takes a `context.Context` and plain values, uses store interfaces defined in the service file, and returns domain errors that the handler maps to HTTP responses.

## Alternatives considered

| Option | Why not |
|---|---|
| A service in every module from the start | The catalog service would only forward calls to the store. It adds a file and an interface with no behaviour to test. |
| Never use services, keep rules in handlers | Rules could only be tested through HTTP, and a second entry point (for example an admin endpoint) would duplicate them. |
| Put rules in the store | The store would mix SQL with decisions, and rules that span two stores would have no home. |

## Consequences

- The catalog stays as it is: `handler -> store`.
- The first service appears with the users module in Phase 6, and the orders module in Phase 10 will rely on it for transactions.
- Adding a service to a module later is a local change, because the handler already depends on an interface and not on the concrete store.
- Reviewers have to apply the rule above. Nothing in the compiler enforces it.
