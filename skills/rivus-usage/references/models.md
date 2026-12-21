# models: look into functions that have no model

A model says, for a function whose body rivus does not read (or cannot read), how taint passes through it (a row of `propagators`). A call of a function without one gives `unmodeled_library_call`, and the flow beyond it breaks (it can be a miss; `references/output.md`).

## models coverage

Which functions, once they get a model, reduce the uncertainties most:

```sh example
rivus models coverage -rules rules.yaml -top 5 ./cases/uncertain
```

- The output is JSON (`rivus.coverage/0`). `symbols[]` is in the order of effect. Each row has `symbol`, `kind` (`unmodeled_library_call`, `reflection`, `dynamic_dispatch` that needs a model), `attributable_to`, `calls` (the number of calls), `functions` (the number of functions that call it), `findings` (the number of findings that pass through that call) and `stub` (the row of a model to start writing).
- `no_symbol`: calls with no symbol (a call of a function value and the like). A model cannot be written for them. `total`: the number of uncertainties that a model can solve.
- When `incomplete` is `true` (`incomplete_reasons`), it is only what was reached before it stopped.
- `-top N`: the top N. `-db <file>`: from the findings in a saved database (`rivus index -flow -db`, `rivus analyze -db`). The other flags are the same as `analyze` (`references/analyze.md`).

```sh example
rivus models coverage -rules rules.yaml -yaml -top 2 ./cases/uncertain
```

- `-yaml`: prints it as a rule file to fill in. The rows of `flows` are **provisional** and carry `TODO`. Decide how the value moves, remove `TODO`, and add `origin: human` once you checked. Only the places that can be written (pointer, slice, map, interface) go in as candidates, from `recv` and the argument types.
- After writing, pass it with `-rules` (`references/rules.md`), run `models coverage` again, and see whether the rows decreased.

## models versions

```sh example
rivus models versions
```

The range of versions of the packages the models were checked for (`verified_versions`: `package`, `versions`, `checked_with`, `checked`, `source`). If the version the target project uses is outside the range, that model differs from the version it was checked for. With `-rules`, those of the project's rules are also printed.
