# Example rules

Rules for libraries and frameworks that rivus does not know on its own. The built-in rules cover
the language and its standard library (and a few third-party libraries in other languages: see
`docs/DECISIONS.md`, ADR-044); what a project uses beyond that (a web framework, its own
request wrappers, its own file helpers) is for the project to say, in `.rivus/rules/*.yaml` (read
without a flag) or with `-rules file.yaml`.

These files are examples to copy and edit, not part of rivus:

- `go-gin.yaml`: built in now (`internal/packs/models/go-gin.yaml`). The file stays, with no rules, because the benchmark scripts name it.
- `go-database-sql.yaml`: what database/sql reads back is a source (label `stored`): second order flows (stored XSS, stored path), with `out`, `field: Type.*` and the `stored_data_boundary` uncertainty.
- `go-macaron.yaml`: macaron (used by Gogs). A wrapper that embeds `*macaron.Context` has to be
  named as a source in the project's own rules (see `bench/gogs/rules.yaml`). Pass it together
  with `go-macaron.rules.yaml`, the rule file that goes with this model file.

- `rust-actix-web.yaml`: actix-web is built in now (`internal/packs/models/rust-actix-web.yaml`); this file has no rules.

What is built in: the standard library, the packages that have no replacement (`serde`, `tonic`, `tokio`, `futures`, `bytes`, `libc`, `http`, `url`...) and the SQL drivers (`sqlx`, `rusqlite`, `sqflite`). A specific framework is not: its model is here.

```sh
rivus analyze -rules examples/rules/go-database-sql.yaml ./...
```
