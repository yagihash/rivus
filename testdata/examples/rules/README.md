# Example rules

Rules for libraries and frameworks that rivus does not know on its own. The built-in rules cover
the language and its standard library (and a few third-party libraries in other languages); what a project uses beyond that (a web framework, its own
request wrappers, its own file helpers) is for the project to say, in model files and rule files under
`.rivus/rules/*.yaml` (read without a flag) or given with `-rules file.yaml`.

These files are examples to copy and edit, not part of rivus:

- `go-database-sql.yaml`: what database/sql reads back is a source (label `migrated/source.stored`, which the built-in xss rule does not take): second order flows (stored XSS, stored path), with `value_from` at an argument, `field: Type.*` and the `stored_data_boundary` uncertainty.
- `go-macaron.yaml`: macaron (used by Gogs). A wrapper that embeds `*macaron.Context` has to be
  named as a source in the project's own model file (a `type:` entry). Pass it together
  with `go-macaron.rules.yaml`, the rule file that goes with this model file.

What is built in: the standard library, the packages that have no replacement (`serde`, `tonic`, `tokio`, `futures`, `bytes`, `libc`, `http`, `url`...) and the SQL drivers (`sqlx`, `rusqlite`, `sqflite`). Some frameworks are built in too (gin and actix-web among them: `internal/packs/models/`); the model of one that is not is here.

```sh
rivus analyze -rules testdata/examples/rules/go-database-sql.yaml ./...
```
