# models: look into functions that have no model

A model says, for a function whose body rivus does not read (or cannot read), how taint passes through it (a row of `propagators`). A call of a function without one gives `unmodeled_library_call`, and the flow beyond it breaks (it can be a miss; `references/output.md`).

## models coverage

Which functions, once they get a model, reduce the uncertainties most:

```sh example
rivus models coverage -rules rules.yaml -top 5 ./cases/uncertain
```

- The output is JSON (`rivus.coverage/1`). `symbols[]` is in the order of effect. Each row has `symbol`, `kind` (`unmodeled_library_call`, `reflection`, `dynamic_dispatch` that needs a model), `attributable_to`, `calls` (the number of calls), `functions` (the number of functions that call it), `findings` (the number of findings that pass through that call) and `stub` (the row of a model to start writing), `package` (the package of the symbol) and `stopped_calls`.
- `stopped[]` is **the list of which model to write next to get the flow back**: the symbols that have a call where the data of a source stops, in the order of `stopped_calls` (then `calls`). `stopped_measured` says whether the run looked for them; an empty `stopped` means "none" only when it is `true`.
- `packages[]`: the same calls counted by package (`package`, `symbols`, `calls`, `stopped_calls`, `findings`), in the order of `calls` (then `stopped_calls`). `-top` cuts it too.
- A call is counted in `stopped_calls` when data of a source reaches an argument or the receiver (also through the parameters of the functions around it) and rivus carries it no further: no result of the call that is not a boolean is read, the call is not a source, a sink or another rule's site, and no function given to it is taken as a callback. It is an approximation, with limits:
  - A call with a result that is read counts as carried on, even when the data ought to go somewhere else too (into the receiver or an argument it writes).
  - Data is followed by parameter, not by field: a caller that taints one field of an argument counts for a call that gets another field of it.
  - With `-db` it is not measured (`stopped_measured` is `false`): a saved database does not keep it.
- `no_symbol`: calls with no symbol (a call of a function value and the like). A model cannot be written for them, and they are in none of the lists. `total`: the number of uncertainties that a model can solve.
- When `incomplete` is `true` (`incomplete_reasons`), it is only what was reached before it stopped.
- `-top N`: the top N. `-db <file>`: from the findings in a saved database (`rivus index -flow -db`, `rivus analyze -db`). It makes the same check as `query -db` (`references/graph.md`): a database made from an input other than the current one is refused with exit code 6; with `-stale` the output carries `stale: true` and `stale_reasons` (with `-yaml`, as comment lines). `-C` says where the source is (without it, the directory the database recorded). The other flags are the same as `analyze` (`references/analyze.md`).

```sh example
rivus models coverage -rules rules.yaml -yaml -top 2 ./cases/uncertain
```

- `-yaml`: prints it as a rule file to fill in. The rows of `flows` are **provisional** and carry `TODO`. Decide how the value moves, remove `TODO`, and add `origin: human` once you checked. Only the places that can be written (pointer, slice, map, interface) go in as candidates, from `recv` and the argument types.
- After writing, pass it with `-rules` (`references/rules.md`), run `models coverage` again, and see whether the rows decreased.

## models versions

```sh example
rivus models versions
```

The range of versions of the packages the models were checked for (`verified_versions`: `package`, `versions`, `checked_with`, `checked`, `source`). If the version the target project uses is outside the range, that model differs from the version it was checked for (a replacement pack is then not put in, and the bodies are read: `references/rules.md`). With `-rules`, those of the project's rules are also printed.
