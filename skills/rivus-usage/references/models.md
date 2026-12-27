# models: look into functions that have no model

A model says, for a function whose body rivus does not read (or cannot read), how taint passes through it (`moves` of a row in a model file). A call of a function without one gives `unmodeled_library_call`, and the flow beyond it breaks (it can be a miss; `references/output.md`).

## models coverage

Which functions, once they get a model, reduce the uncertainties most:

```sh example
rivus models coverage -rules rules.yaml -rules rules.rules.yaml -top 5 ./cases/uncertain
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
rivus models coverage -rules rules.yaml -rules rules.rules.yaml -yaml -top 2 ./cases/uncertain
```

- `-yaml`: prints a model file to fill in (`model:`, `language:`, `entries:`). A function that no file has a row for is written as `function:` with `moves:`, one that has a row as `extend:` with `add:` (a `function:` entry would replace the row). Where neither can be written, a comment says why. The moves are **provisional** and carry `TODO`: decide how the value moves, then remove `TODO`. Only places that can be written (pointer, slice, map, interface) are proposed as destinations.
- After writing, pass it with `-rules` (`references/rules.md`), run `models coverage` again, and see whether the rows decreased.

## models versions

```sh example
rivus models versions
```

The range of versions of the packages the models were checked for (`verified_versions`: `package`, `versions`, `checked_with`, `checked`, `source`). If the version the target project uses is outside the range, that model differs from the version it was checked for (a replacement pack is then not put in, and the bodies are read: `references/rules.md`).

## diff: what a model changed

Analyse the same code before and after adding a row, then compare the two outputs (`-detail summary` is enough):

```text
rivus analyze -detail summary ./... > before.json
rivus analyze -detail summary -rules model.yaml ./... > after.json
rivus diff before.json after.json
```

- Read `warnings` first. A result that is incomplete (`summary.incomplete`) is named there: what is gone may be gone because the analysis stopped, not because of the model. Differences of rules, depth, categories, packages and so on are listed too, as far as the output records them (not the version of rivus, nor most flags).
- A finding here is one source at one sink in one category (the sources of `other_sources` count). `sinks` lists the sinks where something differs: `removed`, `added`, `changed` (the same category, source and sink; `differs` says what, such as `path`, `notes`, `categories`, `models` (the rows that decided something), `guarded_by`, `conditional_nodes` or `shared_state`; `count` means the number of findings at that source and sink differs, for example the instances of a generic function) and `remaining`.
- A finding names only a few of its other sources. The rest are compared by number, for each symbol (`unlisted_sources`: `old` and `new` count all of them, `symbols` the symbols whose number differs), and `may_be_unlisted` marks a removed (or added) source that may be one of the unnamed ones of the other result.
- `work` has `adds_total`, `reanalyses`, `summary_elems` and, for reference only, the time.
- The exit code is 0 whether or not there are differences. It does not say which row cut a finding.
