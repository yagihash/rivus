# Which file wins

"Bundled" files ship with rivus. "Your" files are .rivus/rules/ and -rules.
A *row* is one entry for one function (or type, field, variable) in a model, or one rule.
`bodies` settings are not part of a row: replacing a row does not change them.
Order of loading never changes the result.
A flag that leaves a file or a row out can bring together two items that a `cancel` or a row of yours kept apart:
that is the same error as without the flag. An `extend` of a model row whose target only a flag took away applies
alone: the row is made of what you added, as though you had written it. What stands on a move that you did not add is not
applied, and stderr says so: a check that no move of yours reaches, and `store.read`, `numeric_moves`, `reorders`
and `shared_fields` where your moves make none for them to stand on. So a check added alone hides nothing: the call is
treated as though nothing was said of its moves. A flag that
leaves out the bundled sources and sinks takes those alone: what you add to a row stays.
A use by function that an `extend` of a rule says, and a bundled rule says too, is yours where a flag took out the rows of
the function: it asks for a sink as one that you alone say does. A source that you add to a pair does not bring such a
use back.
When only a pair that an `extend` adds to is gone that way, what it adds to that pair is not applied, and the rest of
the `extend` applies.

## Outcomes

| # | Situation | Outcome | Test |
|---|---|---|---|
| P01 | You write a row for something no bundled file has | added | add-new |
| P02 | You write a function row that a bundled file also has | your-row-whole; a file that drops a bundled fact is named on stderr and in `replaced_rows` of `project_rules[]` (`.rivus/rules/`) or `rule_files[]` (`-rules`) | cli-override-row |
| P03 | `cancel` a bundled function row or rule | removed | cancel |
| P04 | `cancel` it and write your own | your-row-whole; no warning | cancel-and-write |
| P05 | `cancel` something that does not exist | error E-no-cancel-target | cancel-missing |
| P06 | The same target is cancelled twice | removed (once) | cancel-twice |
| P07 | Two rules with the same id | error E-duplicate-rule | rule-dup |
| P08 | Two of your files have a row for the same function | error E-duplicate-row | row-dup |
| P09 | `extend` a rule | union | extend-rule |
| P10 | `extend` a function row | union | extend-row |
| P11 | `extend` something no file has | error E-no-extend-target | extend-missing |
| P12 | `extend` a row of a bundled library the program does not use | not applied, and said on stderr; in `summary.unmatched_rules` where it adds a source, or a use whose label a loaded rule takes | cli-extend-unloaded |
| P13 | `extend` a row that a flag left out | what you added, alone | extend-excluded |
| P14 | Several `extend`s of one target | union of all | extend-many |
| P15 | `extend` adds what is already there | no change | extend-redundant |
| P16 | `cancel` a target and `extend` it, with no row of your own | error E-extend-cancelled | cancel-extend |
| P17 | `cancel`, your own row, and `extend` | extend applies to your row | cancel-write-extend |
| P18 | `extend` a row you replaced without `cancel` | extend applies to your row | override-extend |
| P19 | Your `bodies` setting and a bundled one differ | yours | bodies-user |
| P20 | A flag and any `bodies` setting differ | the flag | bodies-flag |
| P21 | Two of your files set different `bodies` for one target | error E-bodies-conflict | bodies-conflict |
| P22 | A row of a bundled pack with sources and sinks, and the version of its library is outside the checked range | row used; said in `summary.packs.loaded[].outside_verified_versions` and `summary.unverified_versions`; nothing on stderr | cli-version-out |
| P23 | A library is `replaced_by_rows` and a function of it has no row | body not read; the call is assumed to pass; uncertainty `unmodeled_library_call`; the other rows are used | cli-row-missing |
| P24 | No row, and the function has no body or a flag says not to read it | assumed to pass; uncertainty `unmodeled_library_call` | cli-unreadable |
| P25 | A rule does not name a reserved check | the check still hides (`url.host_fixed`: request targets and network addresses only) | reserved-default |
| P26 | A rule names it in `also_report_when_checked` | error E-no-current-form | reserved-opt-out |
| P27 | One label declared twice for the same role / for two roles | accepted / error E-label-role-conflict | label-dup |
| P28 | A source, sink, sanitizer or propagator row of yours, or a function that a rule of yours names, matches nothing in the program | listed in `summary.unmatched_rules` and on stderr | cli-unused |
| P29 | One flow matches two rules | one finding; its `categories` lists both rules | cli-two-rules |
| P30 | You write `value_from: none` for a function a bundled file makes a source | your-row-whole; a file that drops a bundled fact is named on stderr and in `replaced_rows` of `project_rules[]` (`.rivus/rules/`) or `rule_files[]` (`-rules`) | cli-override-none |
| P31 | `extend` with `value_from: none` a row that says nothing of sources | union | extend-none |
| P32 | A `field: T.F` row and a `field: T.*` row | the row of `T.F` alone | field-specific |
| P33 | Rows of `T.F` and `T.*` in several files: the more specific first, then yours | the bundled `T.F` over your `T.*`; your `T.F` over the bundled one | field-specific-across |
| P34 | `cancel` a name with a bundled function row and type row (a `field` row of the name stays) | removed | cancel-function-type |
| P35 | `extend` a name of a function row and a type row with a key that a type cannot say | both rows; E-no-current-form | extend-function-type |
| P36 | A function row with `as: parameter` for an argument, and a type or marker row that makes it a source | the function row alone for that argument | param-specific |
| P37 | `value_from: none` on a function row, and a type or marker row | no parameter of the function is a source | param-none |
| P38 | A bundled function row with `as: parameter`, and your type row | the function row alone for that argument | param-specific-across |
| P39 | `cancel` a name of a function row and a `field` row | the function row removed; the `field` row stays | cancel-function-field |
| P40 | `cancel` a name of a type row and a `field` row | the type row removed; the `field` row stays | cancel-type-field |
| P41 | `extend` a name of a function row and a `field` row | the function row alone takes it | extend-function-field |
| P42 | `extend` a name of a type row and a `field` row | the type row alone takes it | extend-type-field |
| P43 | A bundled `read_anyway` names a function, or its type, and you write its row | your row stands for the function | read-anyway-own-row |
| P44 | A bundled `read_anyway` names a function, or its type, and you `extend` its row | the extended row stands only where the body is not read | read-anyway-extend |
| P45 | A bundled type row, and your function row with `as: parameter` | the function row alone for that argument | param-specific-type-across |
| P46 | A bundled type row, and your function row with `value_from: none` | no parameter of the function is a source | param-none-across |
| P47 | A bundled type row, and your function row that says nothing of the parameter | the type row stays; no warning | param-kept-across |
| P48 | `extend` a row with a use it already has, and a flag leaves out the bundled sources and sinks | what you added stays | extend-same-use |
| P49 | `extend` a row with a source it already has, and a flag leaves out the bundled sources and sinks | what you added stays | extend-same-source |
| P50 | A `match: implementations` row and the row of an implementation itself both say how values pass (moves, `moves: none`, checks) | the row of the implementation alone | match-moves |
| P51 | Both of them say uses | the row of the implementation alone | match-uses |
| P52 | Both of them say what a call gives, or one is `value_from: none` | the row of the implementation alone | match-results |
| P53 | Both of them are about one parameter that is received | the row of the implementation alone | match-parameter |
| P54 | The two rows say facts of different kinds | the facts of both rows | match-other-kind |
| P55 | A `match: implementations` row, and a rule that names an implementation by its function | both uses | match-rule-named |
| P56 | A `bodies` setting for the interface method, and the row of an implementation | the setting stays, without the facts of the match row | match-bodies |
| P57 | A function entry of yours that says `reads_config` and nothing else, and a bundled row of the function | the bundled row stays, and the function also reads configuration | reads-config-only |

## Which row is more specific

A row that names a field is more specific than a row of every field of its type (`field: T.*`). Where both say
`value_from`, the row of the field alone says where its reads come from: they do not add up, and `value_from: none`
there takes the field out of what `T.*` makes a source. Which file is bundled and which is yours matters only between
rows of the same name. With the row of the field cancelled or left out by a flag, `T.*` holds again.

The same holds where a whole value of `T` is a source (a `type` row, the result of a function, a field): a read of a
field of that value that has a row of its own does not take the labels of the whole value. What the program writes into
the field is followed as before, and so is what something else is made of the value (a model, a call that is not read,
another field).

The same holds for what a function receives. An item of a function row's `value_from` with `as: parameter` is about a
parameter of the function: `at: argN`, or `at: recv` for the receiver. It makes that parameter a source with its label,
and alone: what a `type` row (`parameter`, `siblings`, `subtype_parameter`) or a `marker` row says of that parameter
does not add to it. The other parameters are as the broad rows say. `value_from: none` leaves no parameter of the
function a source. An item without `as` is about what a call gives, its result or what it writes into an argument: it
says nothing of the parameter, so the broad rows stay. Both may name one argument. A value that the program hands to a
parameter from another source is followed as before. The values that a callback receives are not parameters in this
sense.

A row with `match: implementations` is about a method of an interface, and stands for the methods that implement it too.
The row of one of those methods itself is more specific, whether it is bundled or yours, and that holds one kind of fact
at a time:

- how values pass: `moves`, `moves: none`, `calls`, the checks on moves, `numeric_moves`, `reorders`, `shared_fields` and a
  `value_from` of `store.read`;
- where values are used: `used_as` (a rule that names the method by its function is not its row: that use adds up);
- what a call gives: `value_from` without `as`, or `value_from: none`;
- what is received: `value_from` with `as: parameter`, for each parameter, as above.

Where the method's own row says something of a kind, the match row says nothing of that kind for that method, also where
it says something else, such as another argument. So `moves: none` on the method leaves no move and no check of the match
row, and a use of the method's own row is the only use. Of a kind that the own row does not have, the match row holds.
`bodies` settings are not part of a row, so they stay.
What a `match` row of yours loses in this way (P50) is listed in `outranked_rows`. A type of a dependency that no alias
or embedding of the code analysed brings in is not reached by the `match` row at all, so it is not listed.

## Extending

The same holds for rules and for model rows.

- `extend: <id or function>` with `add: {...}` only adds. To remove or change something, such as to narrow a condition,
  `cancel` the target and write it whole.
- `cancel` applies first, then your row replaces the bundled one, then every `extend` is added. The result of several
  `extend`s is their union.
- Uses with the same label and position and different conditions stand together: the value is used so when any one holds.
  The exception is `argument_type_is`: the uses that one rule has at one function have the same, or none of them has it
  (E-no-current-form, naming both lines). A rule that names the function has none. To change it, `cancel` the row and
  write it whole.
- `value_from: none` says that the place is not a source. An `extend` cannot add it where the row has sources, nor
  add sources where it is said (E-value-from-conflict): `cancel` the row and write it whole. A `type` or `marker` row
  cannot say it: `cancel` the row.
- An `extend` cannot be extended, and `extend` does not change `bodies`.
- `extend` and `cancel` take the kinds in the order function, type, `field`, `marker`, and go to the first that has the
  name. A function row and a type row of one name are one target, so they go to both: a `field` row of the name is
  reached only when neither is there, and a `marker` row only when nothing else is.
- What an `extend` adds to a type row has to be something a type can say. It is written as for a function (`at:` in
  `value_from`), so where the name is also a type, the sources, uses that a rule is about and every other key are refused
  before the analysis (E-no-current-form), not left out: write your own function row instead.

## What the output lists

- `rules`: the files that were loaded.
- `project_rules[]` (the files of `.rivus/rules/`) and `rule_files[]` (the files of `-rules`), entries of one shape: `cancelled_rows`, `cancelled_rules`, `replaced_rows` (with
  the facts `dropped`), `extended_rows` (checks added, or moves where the bundled row has none), `extended_rules` (checks
  added to a rule) and `removed_sources`. When a file takes something away in one of these ways, one line on stderr says
  so too; a replaced row with nothing dropped does not count.
- `outranked_rows` of the same entries: your `match: implementations` rows that lost a fact to the row of an
  implementation itself. For each row, `language`, `name` and `functions` (the first 20 by name; `more_functions` counts
  the others), each with `lost`, a list of `{fact, to}`: `fact` is `moves`, `used_as`, `value_from` or `adds_check`, and
  `to` says whose row won, `bundled` or `user`. Parameters are decided one by one, so `value_from` is listed also where
  only some of them were lost. One line on stderr names the rows of which a fact is in effect at no implementation that
  the program has.
- `summary.unmatched_rules` and stderr: your rows, and the functions that your rules name, that matched nothing.
  A `match: implementations` row is listed when no function of the program's own code implements it, or it could not be
  expanded. A `marker` row or a `subtype_parameter` row is listed when no function of the program fits it.
- `summary.replaced_bodies`, `summary.body_replaced_packages` and `summary.body_replaced_types`: what was not read for
  `bodies`.
- `summary.packs` and `summary.unverified_versions`: the bundled packs, and libraries used outside the checked versions.
- stderr only, for your `extend`s, each with its file and line:
  - `change nothing`: what one adds that is there already (only the repeated part is named; the rest applies), and what is
    not applied because a flag took its move away. What says a bundled source or use again where a flag leaves out the
    bundled one is not repeated: it is what gives it.
  - `not applied`: one of a row of a pack that is not loaded: the program does not use its library, or the line of the
    pack says why (such as a version that its rows were not checked against). `analyze` leaves it out here when
    `summary.unmatched_rules` names the function already. A command that reads no program does not say it.

Not listed: which checks hide the findings of a rule.
