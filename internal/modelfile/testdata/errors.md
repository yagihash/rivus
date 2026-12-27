# Load errors

Each code has one row here and one case in `TestErrorCodes`.

| code | meaning |
|---|---|
| E-syntax | not one YAML document that reads: broken YAML, a second document, an alias, the same key twice |
| E-value | a value of the wrong kind, or one that the key does not take, such as a day of `on` that has not come, or a check that one rule or `extend` both hides and reports |
| E-missing-field | something that has to be said is not, such as `library` in a file with `bodies.default` |
| E-unknown-field | a key that is not read |
| E-old-format | a key of the old rule-file format |
| E-unknown-label | a label that is not declared |
| E-label-wrong-role | a label of one role used as one of another, such as a source label in `used_as` |
| E-label-name | a label of the user's without `/`, or a bundled file with `/` |
| E-label-role-conflict | one name declared for two roles |
| E-prefix-matches-nothing | a prefix such as `htm.*` that matches no label |
| E-position | a position that the grammar does not have |
| E-position-unimplemented | a position that is in the grammar and is not implemented |
| E-not-yet-usable | a key that is kept for a later version of rivus: `already_checked` in an item of `value_from` |
| E-signature-syntax | a `signature` of a bundled file that does not read as a type |
| E-unknown-condition | a `fact:` that is not known |
| E-condition-field | a field of a condition that is missing or too many, or empty `values` |
| E-empty-list | a list that has to have something, such as `used_as: []` or a pair without `value_from` |
| E-unknown-pair | `to_pair` names a pair that the rule does not have |
| E-duplicate-pair | two pairs of a rule have one name |
| E-duplicate-rule | two rules have one id |
| E-duplicate-row | two rows for one function, type or field, or two facts about one thing |
| E-no-extend-target | `extend` of something that is not there |
| E-no-cancel-target | `cancel` of something that is not there |
| E-extend-cancelled | `extend` of something that is cancelled |
| E-bodies-conflict | two settings of the user's, or two of one bundled file, say different things about the bodies of one target |
| E-key-conflict | keys of one item that do not go together, or a key that its kind does not take |
| E-moves-conflict | `moves: none` together with flows |
| E-value-from-conflict | `value_from: none` together with sources |
| E-version-range | a range of versions that does not read, or a version outside it |
| E-bundled-replace-unchecked | a bundled file keeps bodies from being read without having compared its rows with them |
| E-user-only | a key that only a user's file may have |
| E-bundled-only | a key that only a bundled file may have |
| E-no-current-form | from `Layered.RuleSet`, not from `Load`: a key, or a value of one, that the rule sets of the analysis cannot say |

`Set.Layer` gives E-duplicate-pair, E-duplicate-rule, E-moves-conflict and E-value-from-conflict again, between the items that the flags leave. The message then ends with what a flag left out of the same function, type, field, marker or rule, such as `(a flag leaves out the cancel at a.yaml:2)`.

## Items of a function's `value_from`

`as: parameter` makes an item about a parameter of the function. Each shape below is refused
(`TestLoadRefusesParameterItems`), in a `function` row and in the `add` of an `extend`.

| item | code |
|---|---|
| `{label: http.request, at: recv}` | E-missing-field |
| `{label: http.request, at: result, as: parameter}` | E-key-conflict |
| `{label: http.request, at: result0, as: parameter}` | E-key-conflict |
| `{label: http.request, at: results, as: parameter}` | E-key-conflict |
| `{label: http.request, at: arg0, as: subtype_parameter}` | E-value |
| `{label: http.request, as: parameter}` | E-missing-field |

## `at` of a rule's `used_as` that names a function

A rule file has no language: the name of the function says it. On a function of Rust `self` is `arg0`, so `recv` is
refused with a line that says to write `arg0`. In Go and Dart `recv` is the receiver. Each cell below is a case, in a
rule, in the `pairs` of an `extend` and in its `to_pair` (`TestRuleUseAtReceiver`); `ok` loads and makes a sink.

| at | `a::T::run` | `example.com/a.T.Run` | `package:a/a.dart#T.run` |
|---|---|---|---|
| `recv` | E-position | E-no-current-form | E-no-current-form |
| `recv.f` | E-position | ok | ok |
| `recv[0]` | E-position | E-position | E-position |
| `arg0` | ok | ok | ok |
| `arg0.f` | ok | ok | ok |
