# Moving a file of the old format

A file of the old format (`ruleset:`, `sources:`, `sinks:` and so on) is refused. Rewrite what it says as a model file (`model:`, `language:`, `entries:`) and, for sinks and categories, a rule file (`rules:`); both are in `references/rules.md`. "None" below means that the new format cannot say it.

| Old | New |
|---|---|
| one file with sources and sinks | two files: a model file and a rule file (none where nothing needs a rule) |
| the same function, or the same category of your own, in two files (they added up) | an error: put what the function does in one row; write the second rule of a category as `extend:` |
| a row of a function, type or field that rivus has a row of (it added to that row) | `extend:` with `add:` (`function:`, `type:` or `field:` replaces rivus's row whole) |
| `ruleset`, `origin`, `decided_at`, `model_version` | `ruleset` becomes `model:` in the model file (a rule file has no name); the rest: none, take them out |
| `rationale` | `rationale`, on an entry or a rule |
| `sources[]` `kind`, `symbol`, `labels` | the kind picks the entry (below); `symbol` is its name; each label is an item of `value_from` |
| label `user_input`, `file_content`, your own | a built-in label (`http.request`, `cli.argument`, ...), `file.content`, or one of `labels.value_from` (`org/area.thing`) |
| `kind: call_result`; `out: [N]` | `function:`, `at: result`; with `out`, `at: argN` instead. A function cannot have both a result and an argument |
| `kind: param`; `params: [N]`, `recv` | `function:`, `{at: argN or recv, as: parameter}`; it replaces, for that argument, what `type` and `marker` rows give |
| `kind: param_type`; `type`, `siblings`, `siblings_func` | `type:`, `as: parameter`, with the same two keys |
| `kind: field`; `field` | `field:`; a row of `T.F` wins over `T.*`, so repeat the labels of `T.*` in it |
| `kind: callback_param`; `operand`, `from`, `to` | `callbacks: [{function_at: argN, value_from: [{at: ...}]}]`: N is `operand`; `at` is one `argM` each, `argM...` or `args` |
| `marker`, `marker_call` | `marker:` (Go only) with `as: parameter`, `marker_call` |
| `extends`, `with_param_type`, `exclude_methods` | `type:` (the base) with `as: subtype_parameter` and the other two (and `marker_call`) |
| `sinks[]` `symbol`; `args`, `recv`, `named`, `varargs` | `function:`, one `used_as` for each `at`: `argN` (none of `args`, `named`, `varargs`, `parts`, `field`: `args`), `named.x`, `varargs`, `varargN`. The whole receiver (Go, Dart): `recv` |
| `parts[]` `arg`, `recv`, `named`, `field`; short `field` | the part in `at`: `arg0.A.B`, `recv.A`, `named.x.A`, `[]` for an element (`content`, `value`, `wrapped`, `yield`, `return` quoted) |
| `category` of rivus | a label of `used_as` (`sql.statement` for `sql_injection`, see `references/rules.md`); no rule to write |
| `category` of your own | a label under `labels.used_as`, and a `rule:` of that name |
| `accepts` | the `value_from` of a pair. A sink without `accepts` took every source: under a built-in rule that leaves some out (`file.content`; for `xss` and `css_injection`, your own labels too), `extend:` it with a pair `{function, at}` from those, on a sink without conditions |
| `when_arg_type` (`arg`, `recv`, `types`) | `only_when: [{fact: argument_type_is, of: argN or recv, types}]` |
| `unless_arg_value` (`arg`, `values`, `media_type`) | `not_when: [{fact: argument_constant_is, of: argN, ...}]` |
| `unless_arg_entry` (`arg`, `named`, `key`, `values`, `ignore_case`, `media_type`) | `not_when: [{fact: argument_map_entry_is, of: argN or named.x, ...}]` |
| `unless_header_set` (`recv`, `arg`, `via`, `set`, `seal`, `key`, `values`, `ignore_case`, `media_type`) | `not_when: [{fact: earlier_header_is, "on": recv or argN, ...}]` |
| `sanitizers[]` `symbol`, `flows` | `function:` with `moves` (no `flows`: `{from: args, to: result}`, and `{from: recv, to: result}` for a method) and `adds_check` at each `to` |
| `drops`, `adds`, `neutralises` | `only_on_values_from` is `drops` (`*`: leave it out; `user_input`: write `http.request`, `http.request.body`, `.query`, `.path`, `.header` in full, `rpc.request.message`, `rpc.request.metadata`, `cli.argument`, `cli.stdin`, `archive.entry_name`, `vcs.post_text`, `vcs.file_content`, `validation.target`; no `.*` prefix). No `neutralises`: check `checked.for_every_rule`. Else `adds` is a check of yours under `labels.checks`, and the rule of each category in `neutralises` gets it in `not_reported_when_checked` |
| `propagators[]` `symbol`, `flows`; `pure` | `function:` with `moves`; `moves: none` |
| flow `from`, `to`, `alias`, `keep_shape`, `through_pointer`, `same_shape`, `same_shape_if_target`, `approximate`, `channel`, `bare`, `error_operands` | the same keys in `moves`; reading `from: argN.content`: none |
| a part with a name of your own (`to: recv.v`) | refused: write `value` (or `wrapped`) on both the writing and the reading side |
| flow `context_dependent` | `caveat: {when_used_as: ["html.*"], says: ...}` on an `adds_check` (no other use); a flow without a check: none |
| `numeric_flows`, `reorders`, `shared_fields` | `numeric_moves`, `reorders`, `shared_fields` |
| `calls[]` `fn`, `ret`, `method`, `with` (`param`, `from`), `params`, `mode`, `checked_by` (and `on`, `self_strip_suffix`, `throw`, `writes`) | `function_at`, `return_to`, and the same keys. `on`, `self_strip_suffix`, `throw`, `writes`: none |
| `boundary: stored_data` | `value_from: [{label: store.read, at: args}]` |
| `match: implementations`; `match: exact` | `match: implementations` on a `function:` row (also with checks, not with `calls`); leave `exact` out. Rust and Dart rows cannot say it (Go only): write a row for each implementation |
| `max_implementations`, `allow_sanitizer_expansion` | none, take them out |
| `flows_unless_body`, `reads_body` | `bodies.read_anyway: [{function: ...}]` |
| `replaces_bodies` | `bodies.replaced_by_rows: [{function: ...}]`, one for each function that had a `propagators` row |
| `body_replaced_packages` (`package`, `reason`, `own_code`) | `library`, `bodies: {default: replaced_by_rows, packages, reason}`. `own_code` is gone: your own code in range is replaced too, so list only dependencies to keep it read |
| `body_replaced_types` (`type`, `reason`, `own_code`) | `bodies.replaced_by_rows: [{type: ...}]`, `bodies.reason`; here too your own types are replaced when listed |
| `self_first` | none: a Rust file always counts `self` as `arg0`, and `recv` is `arg0`. Without `self_first: true`, keep `argN` of a function or of a method of a type as it is (`self` was `arg0` there too); add 1 only for a method of a trait that is called through the trait (`dyn` or a generic). With `self_first: true`, keep `argN`, except in a file written for v0.4.8 or earlier: there add 1 for such a trait method in `sinks`, in `out`, and in `sanitizers` of a function without a `propagators` row |
| `read_impls`, `pack`, `verified_versions`, `rejected`, `deferred`, `adopt_rules`, `generator`, `input`, `rules`, `decisions`, `decision`, `globals`, `config_reads`, `runs`, `roles` | none in your files (a model file of yours cannot say them) |

## Example

Before:
```text
sources:
  - {kind: call_result, symbol: example.com/app/req.Param, labels: [user_input]}
sinks:
  - {symbol: example.com/app/db.Raw, args: [0], category: raw_query}
sanitizers:
  - {symbol: example.com/app/valid.Column, drops: ["*"]}
```

After, the model file and then the rule file:
```yaml example
model: example/migrated
language: go
labels: {used_as: [{name: example/sink.raw_query, means: "a query that is run as written"}]}
entries:
  - function: example.com/app/req.Param
    value_from: [{label: http.request, at: result}]
  - function: example.com/app/db.Raw
    used_as: [{label: example/sink.raw_query, at: arg0}]
  - function: example.com/app/valid.Column
    moves: [{from: args, to: result}]
    adds_check: [{label: checked.for_every_rule, at: result}]
```

```yaml example
rules:
  - rule: raw_query
    pairs:
      - {pair: input, value_from: [{label: "*"}], used_as: [{label: example/sink.raw_query}]}
```
