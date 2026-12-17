# ADR 0001: Modular monolith

Status: accepted

## Context

Ghafwa needs a catalog, cart, orders, payments, shipping and users. It is built by one developer and deployed as one service. The business parts depend on each other closely: an order must check stock and price inside one database transaction.

## Decision

Build one Go application organised as modules (`internal/modules/<name>`), with shared technical code in `internal/platform` and wiring in `internal/app`. Each module is one package that exposes a small public surface and owns its tables.

## Alternatives considered

| Option | Why not |
|---|---|
| Microservices | Network calls, separate deployments and distributed transactions for a problem that does not need them. Orders and stock must stay in one transaction. |
| Layers by type (`handlers/`, `services/`, `repositories/`) | Code for one feature ends up scattered across the tree, and it does not scale to several features. |
| Full hexagonal / clean architecture | More interfaces and packages than the project needs at this size. |
| One flat package | Fine for the first week, but gives no boundaries as modules grow. |

## Consequences

- Features are easy to find and change in one place.
- A module can later be extracted into a service if there is a real reason, because its boundary already exists.
- Boundaries between modules are conventions, not compiler rules, so they depend on discipline and review.
- Passing data between modules needs small interfaces, which adds some code.
