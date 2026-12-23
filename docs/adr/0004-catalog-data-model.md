# ADR 0004: Catalog data model

Status: accepted (2026-12-23)

## Context

The shop is shown in English and Arabic. Each category describes its products differently: a mattress has a height and a firmness, a sheet has a color and a thread count. Admins and assistants change stock while other changes may be happening.

## Decision

- Customer-facing text is stored in two columns, `_en` and `_ar`.
- Product specs and variant options are `JSONB`. The allowed keys and values per category are written in Go (`internal/modules/catalog/attributes.go`).
- Stock is changed by a difference (`+5`, `-2`) in one `UPDATE` that refuses to go below zero.

## Alternatives

- A translations table: useful for many languages, but we have two, and it adds a join to every read.
- Attribute definitions in database tables: a new category would need no deploy, but we would have to build and protect screens to manage them.
- Writing the new stock total: simpler to repeat safely, but two edits at once lose one of them.

## Consequences

- A third language needs a migration.
- A new category or attribute needs a code change.
- Sending the same stock change twice applies it twice.
