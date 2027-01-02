# Model files and rule files: your own sources and sinks

rivus has models and rules for the standard library and some libraries built in. A project writes its own entry points, sinks and models of the frameworks it uses, in two kinds of file:

- A **model file** (`model:`) says what a function does: where values come from, how they move, what checks them, where they are used.
- A **rule file** (`rules:`) says which sources must not reach which uses.

## How to put them in

- `<the analysed directory>/.rivus/rules/*.yaml` (and `*.yml`): read with no flag, in name order (the names are printed on standard error; symbolic links and files that are not regular are refused).
- `-rules file.yaml`: adds one (it can be repeated). A file that writes rows or rules of its own cannot be given twice (also a project file again by `-rules`): they are duplicates.
- `-rules builtin:name`: puts in a bundled pack even when the program does not use its library (`builtin:go/gin` narrows to one language). `-rules-exclude builtin:name`: takes off a pack that comes in by itself.
- `-no-project-rules`: do not read `.rivus/rules/`. `-no-builtin-rules`: do not read the built-in files (automatic packs stop too; a named pack still comes in). The bundled rule file still applies to the uses in your rows.
- `-no-builtin-sources-sinks`: take off the built-in sources and sinks only. A built-in use stays a sink only under a rule of yours. What your `extend` repeats stays yours: a bundled rule's `function` use also under `-no-builtin-rules` or `-rules-exclude`, a row's label or `value_from` under this flag (`references/precedence.md`).
- One file is one YAML document. A key that is not known, or anything else that cannot take effect, is an error with the file, line, code and fix. A file of the older format is refused.
- Some keys are notes for who reads the file, and change nothing in the analysis: `means` of a label; `at` of a `store.read` value (the function is marked whatever position it names); and the `rationale` of a `cancel`, of an `extend` in a model file that adds only `moves`, `numeric_moves`, `calls`, `reorders`, `shared_fields` or a `value_from` of `store.read` to a function that already says how values pass, and of a rule or an `extend` in a rule file that names no `function`.
- The list of the files read is `rules` of the output.

Before analysing, check what matches with `rivus sites` (fast). `summary.unmatched_rules` of `rivus analyze` names your rows that met nothing, and the arguments of a row (`at`) that the function does not have.

```sh example
rivus sites -rules rules.yaml -rules rules.rules.yaml ./cases/hello
```

## Bundled packs

A pack holds the models of one library. Add one to rivus only for a library that many projects depend on; what is specific to one project goes in `.rivus/rules/`.

- Go: chi, echo, fiber, gcp, gin, go-github, grpc, otel-contrib, sqlx, storage, validator, validator-v9
- Dart: dart_frog, dio, gcp, github, googleapis_auth, grpc, protobuf, shelf, shelf_router, sqflite, sql
- Rust: actix-web, axum, google-cloud-storage, grpc, octocrab, web

- A pack comes in when the program uses its library: the project, or a dependency whose body was read, calls a function of it, holds its type, or imports its driver with a blank import. A library that is only declared does not count. With `-no-deps`, `-dep-depth` or bodies that are replaced, a use inside a body that was not read cannot be seen.
- Replacement packs have no source or sink but keep the library's bodies from being read. They come in only for a version that was checked (else `summary.packs.not_loaded` says `version_outside_verified` or `version_unknown`, also with `-rules builtin:name`). To read the bodies: `-rules-exclude builtin:name` or `-read-declared-bodies`.
- `summary.packs` says which came in and why others did not (`references/output.md`). With `outside_verified_versions: true` the rows were not checked for the version in use. A row of `deps_unread` means a version could not be read, or is not to be trusted.

## A model file

```yaml example
model: example/myproject
language: go            # go, dart or rust
labels:                 # your own labels (organization/area.thing)
  value_from: [{name: example/source.stored, means: "a value kept by the project"}]
  checks: [{name: example/check.column, means: "one of the allowed column names"}]
entries:
  - function: example.com/app/req.Param     # what a call gives
    value_from: [{label: http.request, at: result}]
  - function: example.com/app/web.Handle    # an argument that a framework passes (from 0, the receiver not counted)
    value_from: [{label: http.request, at: arg1, as: parameter}]
  - type: "*example.com/app/web.Request"    # every parameter of this type
    value_from: [{label: http.request, as: parameter}]
  - field: example.com/app/models.Comment.* # every field of this type
    value_from: [{label: example/source.stored}]
  - function: example.com/app/db.Exec       # a sink
    used_as: [{label: sql.statement, at: arg0}]
  - function: example.com/app/strs.Join     # how a value moves (a function with no model breaks the flow)
    moves: [{from: arg0, to: result}]
  - function: example.com/app/valid.Column  # a check on the result
    moves: [{from: arg0, to: result}]
    adds_check: [{label: example/check.column, at: result}]
```

- **Labels.** Sources: `http.request` (also `.body`, `.query`, `.path`, `.header`), `rpc.request.message`, `rpc.request.metadata`, `cli.argument`, `cli.stdin`, `file.content`, `archive.entry_name`, `vcs.post_text`, `vcs.file_content`, `validation.target`; `store.read` only marks a read from a datastore (no rule can name it: declare a label of your own for stored values). Uses: `sql.statement`, `sql.bind_value`, `url.request_target`, `network.address`, `file.path`, `http.redirect_location`, `process.program`, `process.arguments`, `html.response_body`, `html.markup`, `css.response_body`, `api.resource_name`, `store.write`. Checks: `html.escaped`, `js.string_escaped`, `json.encoded`, `url.percent_encoded`, `url.host_fixed`, `converted.number`, `checked.for_every_rule` (hides under every rule). Your own are declared under `value_from`, `checks` or `used_as` of `labels`. `store.write` needs `store: {name: ..., key: ...}`, with one of `fixed`, `type_of_value`, `from_names` or `constant_argument` in `key`. A use whose label no loaded rule takes (and whose function and place no rule names) makes no sink: rivus warns of it on stderr, with the file and the line, when the use is in a file of yours. An `extend` of a row of a pack that is not loaded is not warned of this way.
- **A use** makes a sink only where a rule is about it: by its label, or by naming the function and place. A source is followed to a use only where a pair takes its label: `any_except` pairs take your labels, `xss` and `css_injection` list only built-in ones.
- **Kinds of entry**: `function`, `type`, `field`, `marker` (Go: the parameters of the implementations of an interface with a matching method; a glob of method names), `extend`, `cancel`. A type row's `as` is `parameter` (with `siblings: true` and `siblings_func`, the string parameters beside it) or `subtype_parameter` (with `with_param_type`; the type is a base class; not for Rust). In Go, `subtype_parameter` meets only the methods of the row's type itself (write the receiver, such as `*import/path.T`).
- `empty_when_received: [URL.Host]` (Go; on an `as: parameter` item of a `type:` row) names fields, by their path from the value, that a value of the type usually does not carry as it is handed to the code: the `URL.Host` of a request that a server received is usually empty, and is set only when the client sends the absolute form of the request line (`GET http://host/…`). A sink that reads one of them (`at: arg0.URL.Host`) of the received value itself, handed on as it is, gives no finding but a `received_value_sent` note at its call (one per call, counted in `summary`): check it if the program relays what it receives. The built-in row of `*net/http.Request` says `URL.Host`. The note can stand beside a finding at the same call. There is a finding where the field was written, where the field is read and used by itself (`r.URL.Host`), where `r.URL` is put into another value, where a function with no body and no model was given the value or a part of it that can hold what is written, also in variadic arguments, a slice, a map, a struct or a closure (a part counts even where the function could not write the field through it: one finding more than there is), and where a model made another value of it without `keep_shape`. A copy is not another value: what a move of rivus's own of the standard library returns as a whole value of the same type (`r.Clone(ctx)`, `r.WithContext(ctx)`) is the received value still; the context given beside it goes to the context of the copy only. Fields of another name are read as ever. `WithContext` shares the `URL` with the original in Go, but not in rivus: a host written through one copy and sent through the original or another copy gives only the note. A field that the type does not declare is an error. The key is refused on `function:`, `field:` and `marker` rows, on `subtype_parameter`, in Dart and Rust, and in the `add` of an `extend`: an extend adds rules beside the row's, and a label keeps the field empty only where every rule that gives it says so. To say it for a type of a built-in row, write the whole row (yours replaces it).
- `value_from: none` says that a function or field is not a source. It does not remove what comes from the receiver: a result made of the value of a receiver that is a source (or of an argument) is still followed, and a `function:` row whose `none` takes no source away is listed in `summary.unmatched_rules` with `no_source`.
- **A `function:` row for a function that a built-in file has replaces that row whole**, with its sources, sinks and checks. To add to it, use `extend` with `add`. `cancel: <name>` takes it out. Which row wins, and what `extend` and `cancel` do in each case, is the table of `references/precedence.md`.
- **A check can make findings disappear**, so write one only after reading the function. It hides under a rule that names it in `not_reported_when_checked` (the built-in rules name `converted.number`; `ssrf` also names `url.host_fixed`). rivus itself puts `url.host_fixed` on what the path, the query and the fragment of a Go `*url.URL` give its text (`String`): it cannot name the host of a request. The mark is put only where every use of that text, in the function that calls `String`, gives it to a sink of a rule that names the mark, as it is or with more added after it; `ssrf` is quiet there. Where the text is sliced, passed to another function, stored or returned, it takes no mark. Every other rule reports the value (`open_redirect` too: a path can make a relative URL name another host). That mark hides only under a rule that names it. A URL that the function made with no `Host` before the call on every way (`&url.URL{Scheme: "http", Path: x}`, `Host: ""`) takes no mark, since its path can be the host. In a function that writes such a URL into a field, an element, a map, a channel, a package variable or through a pointer, no URL takes the mark. A copy of a URL has the `Host` that the URL had when it was copied. `caveat` and `only_on_values_from` narrow it. In an `extend`, write `moves` beside the check: without the built-in row (`-no-builtin-rules`), a check alone does nothing. On a function of the project whose body is read, it holds for the result and, in a direct call, what `moves` writes; sinks inside are still reported.
- `reads_config: true` on a `function:` entry says that what the function returns is a setting of the project, so that the trace of where a value of a condition comes from ends there (`config_read`); it changes no finding. It is not part of the row: an entry that says only this replaces no bundled row and leaves the body read, and `moves` and the other keys beside it do what they do without it. It takes no `match`, and `add` of an `extend` does not take it.
- `signature` (on a `function:` entry) is the type the entry is for: a function type without the receiver. In Go it is written with the whole import path of each named type (`func(string) (*net/http.Response, error)`); names of parameters and results do not count. It is read in Go, Dart and Rust, and one that does not read as a type is refused with its line (Go is parsed when the file is read; Dart and Rust need only paired brackets and a `(` there, and Dart is parsed again when the program is read). In Dart it is a Dart function type with each type written by its name alone, without its library (`Future<Response> Function(Uri, {Map<String, String>? headers})`): names of positional parameters do not count, named parameters are written with their names, a getter is `T Function()`, a setter `void Function(T)` and a constructor `Type Function(...)`. **Go and Dart are held against the program; Rust is not.** Where the function has another type, the whole entry is left out (moves, checks, `value_from`, `used_as`, `reads_config`), as if it were not written: a bundled row that it replaced is in use again, and an `extend` of the name applies (by itself where nothing else is left; a `cancel` stays). Each such entry is a line of stderr and an item of `summary.signature_checks` (`references/output.md`). Where the type cannot be told (Rust, `-ir`, type arguments that cannot be put in the declaration, a type that does not resolve), the entry is used and listed as `unverified`. An entry for `/v*` is left out only where no major of the program has the type.
- `facts`, `checked` and `decision` are for the files rivus embeds, and refused in yours. Not writable yet: `calls` of a method of an operand (`{Self}`), what a call writes through its parameters, records of checked versions, a check that relabels, roles, globals, what a call runs and `also_report_when_checked` of a rule.

```yaml example
model: example/extend
language: go
entries:
  - extend: (*net/http.Client).Do
    add:
      used_as: [{label: url.request_target, at: arg0}]
  - extend: net/url.QueryEscape
    add:
      moves: [{from: arg0, to: result}]
      adds_check: [{label: url.percent_encoded, at: result}]
```

```yaml example
model: example/fields
language: go
entries:
  - function: example.com/app/client.URLOf   # only the URL of the argument comes out
    moves: [{from: arg0.URL, to: result}]
  - function: example.com/app/client.NewRequest   # the second argument goes into the URL of the result, and nowhere else
    moves: [{from: arg1, to: result0.URL}]
```

### Assignments as sinks (Go)

A `field:` entry with `used_as` makes an assignment to the field a sink; its position is `at: value`, what is assigned (or a parameter of an assigned function with `on: return`, below). The field is the type and the names below it, as in `net/http.Request.URL.Host` (with `on: return`, one name: below). It may stand alone or beside `value_from`; a rule takes its label as any other, and the finding's sink is the line of the assignment.

```yaml example
model: example/redirected
language: go
labels:
  used_as: [{name: example/url.host, means: the host a request goes to}]
entries:
  - field: net/http.Request.URL.Host
    used_as: [{label: example/url.host, at: value}]
    rationale: the request goes to the host of its URL
```

- With that row, `q.URL.Host = v`, `u := q.URL; u.Host = v` (the field read in the same function), and `q.URL = u` or `&http.Request{URL: u}` (what `u` holds at `Host`) are sinks. `u.Host = v` on a `url.URL` of its own, a copy (`u := *q.URL`) and another field (`Header`, `URL.RawQuery`) are not.
- A variable taken from the field in another function (a helper that is given `q.URL`, a closure that captures it) is not followed.
- Names are not looked for in the program, so a name that the program never uses is quiet. A name that a listed type does not declare puts the row in `summary.unmatched_rules`; an assignment above the named place (`q.URL = u`) then also reads the assigned value whole, with `field_unresolved`. An embedded field is named like any other (`Outer.URL.Host`, not `Outer.Host`). The declarations of a package whose functions are not read (the standard library mostly) are not listed, so a misspelled name below such a type is not noticed: check the row with `rivus sites`. A path that meets no field of the program at all is in `summary.unmatched_rules`.
- No `*`, `[]`, quoted name, condition or `store`; `extend` cannot add `used_as` to a field; Dart and Rust refuse it.

### Values at the return of an assigned function (Go)

A use with `on: return` is about the function that is assigned to the field, not about the assignment: what that function leaves in a parameter when it returns is a sink. It is for a callback whose caller uses the value afterwards. The built-in rows say it for `httputil.ReverseProxy.Director` and `Rewrite` (below, "Where a request is sent"); a row of yours for one of those two fields replaces the built-in one.

```yaml example
model: example/proxied
language: go
labels:
  used_as: [{name: example/url.host, means: the host a request goes to}]
entries:
  - field: example.com/app/proxy.Proxy.Direct
    used_as: [{label: example/url.host, at: arg0.URL.Host, on: return}]
    rationale: the proxy sends the request to the host of its URL after Direct returns
  - field: example.com/app/proxy.Proxy.Rewrite
    used_as: [{label: example/url.host, at: arg0.Out.URL.Host, on: return}]
    rationale: the proxy sends the outgoing request to the host of its URL after Rewrite returns
```

- `at` is `argN`, a parameter of the assigned function (from 0; the receiver of a method value is not one), whole or a field below it. `on` takes only `return`. A row whose field is not of a function type, or whose function type has no `argN`, stops the run with the line of the row; a field that the program does not have is in `summary.unmatched_rules`.
- The `field:` of such a row is the type that declares the field, and that one field: a path through another field (`pkg.Outer.Proxy.Director`, or through an embedded one) stops the run with the line of the row. The fields of a generic type and of a type declared in a function are not listed, so these checks are not made below one: a path through a field is in `summary.unmatched_rules` instead, and an `argN` that the function does not have takes nothing. The row of the declaring type (`net/http/httputil.ReverseProxy.Director`) covers an assignment however the value of the type is held.
- The assignment is `&T{Field: f}` or `x.Field = f`, in the project. `f` is a function literal (also one that captures outer values), a named function, a method value, a local that holds one of them, or a parameter of a helper that is given one (up to three calls up). The finding's sink is that function, and its path shows where the value was written. All of its returns are one sink.
- A function that is not found (a variable that several functions are stored in, a field, a result of a call, a function of a dependency) is not checked: the assignment has an `unresolved_callee` uncertainty whose detail starts `exit_sink_unresolved:`. An assignment inside a dependency is not looked at.
- What the parameter held when the function was called and that the function did not write is not counted: a request is a source itself, and a `Director` that writes a fixed host is quiet. `r.URL.Host = r.Host` is counted.
- Taint only adds: a write of an input followed by a write of a constant is still reported.
- The sink belongs to the function, so a call of the function by the project also reaches it with what the call gives and the function writes. Where the project calls a stored `Director` itself and several functions are assigned to it, their flows may be mixed.

### Where a request is sent (Go)

The built-in `ssrf` rule also reads the `URL.Host` of a request where it is sent: at `(*http.Client).Do`, `(*http.Transport).RoundTrip` and `(http.RoundTripper).RoundTrip`, and when a function assigned to `httputil.ReverseProxy.Director` or `Rewrite` returns. So a host written into a request that was made elsewhere or received is reported (`r.URL.Host = v`, `out.URL = u`, `&http.Request{URL: u}`).

- Quiet: a fixed destination (also through `SetURL`, `NewSingleHostReverseProxy`, `target.JoinPath(path)` or `target.ResolveReference(&url.URL{Path: p})`), a write to a header or `RawQuery`, a request that is written and not sent (handed to the next handler), and a received request relayed as it is (a `received_value_sent` note, also through `Clone` or `WithContext`). A request that `NewRequest` made and that is sent unchanged is one finding, where it is made.
- Reported although harmless:
  - A fixed host written over a value from outside (`out.URL = r.URL` or `u := *r.URL`, then `.Host = "a.example"`): writes are not ordered.
  - A request relayed after a function with no body and no model was given it or a part of it: `hook(r)`, where nothing is known to be in the variable `hook`. It is so also where only a part was given (`hook(r.Header)`), and where the function was given a function that writes `r.Host` of the received request, not the host of its URL.
  - `r.URL = r.URL.JoinPath("x")` on a received request, and a fixed `target.JoinPath(p).String()` that is parsed again.

### Positions

`recv`, `argN`, `args`, `result`, `resultN`, `results`; `named.x` (Dart, in `used_as` and conditions); `varargs`, `varargN` (Go); `throw`, `throw.name` (Go and Dart, only in the `to` of `moves` and `numeric_moves`: below). **In Rust the receiver is `arg0`**: in a rule file `at: recv.sql` is refused, so write `arg0` everywhere.

- Go: `varargN` is one variadic argument and `varargs` all of them (`argN` of the variadic parameter is the whole slice). Where they cannot be told apart (`f(x...)`), all are taken, with a `model_approximation` note. A check (`adds_check`) at `varargN` on a move to `varargs` is refused, as one at `argN` on a move to `args` is: write `at: varargs`, or move to `varargN`.
- Go: beside a body that is read, `adds_check` at `varargN` takes only what the body writes to that argument for clean, and at `varargs` to every one. Where the arguments cannot be told apart, or two of them may be the same place, what the body writes there is still reported.
- `used_as: [{label: sql.statement, at: recv}]` (Go, Dart) is for a receiver that is itself what is used (`query.Run()`): the receiver is read whole, and no argument unless another use names it. At a function with no receiver it takes nothing and is listed in `summary.unmatched_rules` (`at`).
- **A sink where an object is made and one where it is sent (Go).** Where one sink of a rule reads an argument that a model's `moves` puts in a field of the object the call returns (`net/http.NewRequest` puts the URL in `result0.URL`), and another sink of the same rule reads that field of an object it is given (`at: arg0.URL.Host` at `(*net/http.Client).Do`), a value that goes the whole way as the call put it there is one finding, at the call that made the object; none is made where it is read. The built-in `NewRequest` and `Do` / `RoundTrip` rows are such a pair, and any rows of this shape are one, yours too. The finding of the call that made the object has to be reported: a call inside a dependency, or one that a condition of its row takes the use away from, makes no pair. Both are reported where the value may not be in the place it was given: the object was kept in a package variable, a field was read out as a value and written (`q.URL.Host = q.URL.Path`), another value was written to the field, the object went to a function with no body and no model, or a model made another object of it (a move of rivus's own of the standard library that returns a copy of the same type, such as `Clone` and `WithContext`, leaves the places as they are; a row of yours or of a pack does not). Data that such a function was given anywhere in the same source counts, and a function of your own that returns the object it was given can lose the fields apart: one finding more than there is in both cases.
- `used_as` may name a part: `arg0.Query`, `arg1[].SQL`. A field named `content`, `value`, `wrapped`, `yield` or `return` is quoted: `arg0."value"`. A name that no line of the program uses reads the value whole, with `field_unresolved`. In Go it does not where the declared type of the argument has the whole path (`arg0.URL.Host` at `(*net/http.Client).Do`): only the field is read. Where the declaration does not tell (an interface, a generic type, a type declared in a function, a name promoted from an embedded struct: write `arg0.Base.Host`), such a name still reads the value whole. This is of `used_as` alone, not of `from` and `to` below.
- `from` of `moves` and `numeric_moves` may be a field of `argN` or `recv` (`arg0.URL`, `recv.cfg.addr`): only what the field holds moves (through a pointer, what the pointed value's field holds), and all of it where the whole argument is a source. A name that the type of the argument does not declare reads the value whole, with `field_unresolved`: write a field of an embedded struct of Go through that struct (`arg0.Base.Host`, not the promoted `arg0.Host`). Where the fields of the type are not listed (an interface, a generic type, a type declared in a function), a name is only held to the fields of the whole program. No other step goes with it (`[]`, `.value`), nor a key such as `alias` or `keep_shape`.
- `to` of `moves` may be a field of one result, `argN` or `recv` (`result0.URL`, `arg1.cfg.addr`, `recv.addr`): the value moves into that field alone, so a use of the whole value finds it and a read of another field does not. Names are read as in `from`, and a name that the type does not declare writes the value whole, with `field_unresolved`. The value is also written whole, with that note, where its type does not say where a field of it is: an interface (not a pointer that was just converted to one), a named slice or pointer type given as it is (behind a pointer to it, the field is written as below a type that is not listed), a list or a map of Dart, and every value of Rust. No other step goes with a field (`[]`, `.value`, a number as in `result.0.URL`), nor does `results` or `args` take one, nor a key such as `alias`, `keep_shape`, `same_shape`, `same_shape_if_target` or `channel`.
- `to` of `moves` and `numeric_moves` may be `throw`, what the function throws (a Dart exception, the value of a Go `panic`), or `throw.name`, one field of it. A `catch` gets the value, in the function that has the call or in a caller that the exception reaches (through `await` too), as it gets what a body that is read throws: the types of the clauses are not told apart, and a future's `catchError` does not get it. In Go `recover()` gets it. With `throw.name`, a read of that field finds the value and a read of another field does not, while a use of the exception as a whole (`'$e'`, `e.toString()`) finds it; with `throw`, every read does. The type of what is thrown is not written, so the name is not checked against it: with a misspelled one, only a use of the whole finds the value. Only `bare` and `approximate` go with it; `from` and every other key refuse `throw`, and so does Rust. A function of the Dart SDK whose row says it has no `unsupported_construct` note for what its exception may carry, for any of its arguments, except where the call can run code of yours, whose exceptions the row does not speak for: it is given a function, or it decodes JSON with a `reviver` or with a codec other than `json`. Write it in an `extend` to keep the moves of a built-in row. The built-in rows of the Dart SDK say it for `int.parse`, `double.parse`, `num.parse` (`throw.message`), `BigInt.parse`, `Uri.parse`, `DateTime.parse`, `jsonDecode`, `json.decode`, `base64Decode`, `base64.decode` and `utf8.decode`.

```yaml example
model: example/thrown
language: dart
entries:
  - function: package:shop_sdk/sku.dart#Sku.parse
    moves:
      - {from: arg0, to: result}
      - {from: arg0, to: throw.source}   # it throws FormatException(message, text)
```

- In `moves`, `.value` is a part held apart from the whole (a value that is kept but not printed), and `recv[argN]` the part that a constant argument picks (quote it). `moves: none` says that nothing moves.
- A move may say `alias`, `keep_shape`, `through_pointer`, `into_held`, `same_shape`, `bare`, `channel`, `error_operands` or `approximate: "why"`.
- `same_shape: true` says that the call only moves `from`, as it is, so that a field of it stays apart from the others. It goes with the whole result or argument, and with the elements: `{from: arg0[], to: "result[]", same_shape: true}` says that each element of the result is one of the argument's, as of `Future.wait` of Dart. What the argument holds outside its elements (a field of an `Iterable` class of the project) may be any element, whole: a read of any field of an element finds it. So may what an object of a class of the project that implements `Future` holds in its fields, where what moves is a future or a list of them; and in a program that has a class with a supertype of the SDK, what a function passes to such a move from its own parameter is whole for its callers too.
- `alias: true` says that the result is the same storage as the `from` argument. In Go, where that argument is an interface (or `args`, as of `io.MultiWriter`), it is what the interface refers to: a write through `bufio.NewWriter(&b)` is a write to `b`. Where rivus cannot tell that (an interface that a call returned, a field, an element, a package variable, a captured variable), a write through the result has an `unsupported_construct` note, as has a write through a branch that joins such a result of an interface type with another value; where the result is stored, returned, sent to a channel or bound as a method value, the call that made it has an `alias_unfollowed` note. Where the object is made in that function, the note is only for what leaves it (or what a closure captures) while the object is also used by another name (`return bufio.NewWriter(b), b`); what a called function does with the result it is given has no such note.
- `into_held: true` (Go only) is for a call that decodes into what is already there: where `argN` is the address of a variable that holds a pointer, an interface, a map or a slice, what the variable holds is written too (`x := o; json.Unmarshal(b, &x)` writes `o`). Of a variable of an interface type only what a pointer in it points to is written: a map or a slice held by an `any` is replaced, not written. The built-in rows of `json.Unmarshal`, `json.Decoder.Decode`, `xml.Unmarshal` and `xml.Decoder.Decode` say it. **Do not say it of a function that puts a new value in the variable** (`errors.As`, `Scan` of `database/sql`): the old object would be reported as written. It goes with `to: argN` alone (not a cell, `.content`, a part or a field), and not with `keep_shape`, `same_shape`, `same_shape_if_target`, `alias` or `channel`. The order of the statements is not read for what such a variable holds: one that was given another object before the call, or is given one after it, is reported for both.

### Sinks that depend on the call

`not_when` of a use takes the use away from a call that any of its facts holds at; `only_when` keeps it only at a call that every one of its facts holds at. Both take `argument_constant_is` (`of`, `values`), `argument_map_entry_is` (`of`, `key`, `values`; Dart) and `earlier_header_is` (`on`, `via`, `set`, `key`, `values`, `seal`; Go); `only_when` also takes `argument_type_is` (`of`, `types`). Each fact at most once in each list, and the two lists may say the same fact with different values. A fact holds at the same calls in either list, so where it cannot be decided (not a constant, or set in another function) the use of `not_when` stays and that of `only_when` does not, with no note and no count. The uses of one rule at one function must have the same conditions: give a use for the other case a label of another rule. `media_type: true` ignores `; charset=...` and case (values in lower case; `*+json` matches the ending), `ignore_case: true` the case of the key. `values` takes a `*` only as the first character (`*suffix`, with or without `media_type`): a constant with a `*` elsewhere cannot be written. `types` are compared as written (`*net/http.Request` is the pointer type). `of` of `argument_type_is` may be `varargN` (Go only), one variadic argument. A call that is not given it does not satisfy the condition. Where the arguments are passed on as a slice (`f(x...)`), the callers say what it is, if the function only passes the slice on and reads it (an element, `len`, `cap`, `== nil`); one that it also writes into or hands to anything else is not told. Where nothing can, the use is taken and the finding has a `dynamic_dispatch` note.

```yaml example
model: example/orm
language: go
entries:
  - function: (*example.com/orm.DB).First
    used_as:
      # a string first is SQL; a number is a primary key
      - label: sql.statement
        at: vararg0
        only_when:
          - {fact: argument_type_is, of: vararg0, types: [string]}
```

```yaml example
model: example/xss
language: go
entries:
  - function: (net/http.ResponseWriter).Write
    used_as:
      - label: html.response_body
        at: arg0
        not_when:
          - fact: earlier_header_is
            "on": recv
            via: (net/http.ResponseWriter).Header
            set: (net/http.Header).Set
            seal: (net/http.ResponseWriter).WriteHeader
            key: content-type
            ignore_case: true
            media_type: true
            values: [application/json, "*+json", text/plain]
```

- A fact holds only for constants that are sure: a header `Set` in the same function on every path before the write (and no other call given the writer in between), a map literal written in the call. Types such as `text/plain` or `application/json` are taken as not interpreted as HTML; `nosniff` is not looked at. Read `summary.sinks_suppressed_by_condition` and pass this premise on.
- Without any condition written, an `ssrf` or `open_redirect` sink (Go, Dart) is not reported when the constant text before the value fixes the host (`"https://api.example.com/users/" + name`). In Go, the URL that `url.Parse`, `url.ParseRequestURI`, `(*url.URL).Parse` and `http.NewRequest` (`WithContext`) make from such a string has a `Host` and a `Scheme` that hold nothing of the value, so a sink of a rule that reads them (`at: arg0.URL.Host`) is not reached by it; the path and the query hold it as before.

### Calls of what a function is given

`callbacks` says that the function at `function_at` receives values from outside; `calls` says that the function calls what it is given (`function_at`), or for Rust a `method` of its receiver's trait, `with` which operands, and where the result goes (`return_to`). Also `params`, `mode` (`call`, `go`, `defer`).

The call graph of Go also follows your rows where they change a built-in one, with `-no-builtin-rules` too: for a function of the standard library that calls a function it is given (`slices.SortFunc`), a row of yours or a `cancel` leaves only the calls that your row and the `extend`s write. What a function runs by the type of an operand (`fmt.Sprint` calls `String`) cannot be written in your files: a `cancel` of the function takes it out, and a row of yours for the function or an `extend` leaves it. A function that no built-in file has a row for cannot be cancelled (`fmt.Append`, `sort.Stable`).

```yaml example
model: example/calls
language: go
entries:
  - function: example.com/app/web.Route
    callbacks:
      - function_at: arg1
        value_from: [{label: http.request, at: arg1...}]
  - function: example.com/app/iter.Map
    calls:
      - {function_at: arg1, with: [arg0], return_to: result}
```

### A value that is checked from the start (`already_checked`)

An item of `value_from` may say that its value needs no function to check it: whoever makes the value already did. Each check is `{label, guaranteed_by}`: `label` as in `adds_check`, and `guaranteed_by` (required) says who sees to it. The value is then what it would be after one call of a function whose `adds_check` names those labels, and a rule hides it only where it names them in `not_reported_when_checked`, so declare a label of your own and add it to the rules that the guarantee covers. It works in every `value_from` that makes a source (not on `store.read`, which only marks a call). What it takes away is in the output: `already_checked` lists the flows with your reason and `summary.already_checked` counts them, and an item that was put on no value is in `summary.unmatched_rules` (`references/output.md`), so read them after writing one. Labels that the output does not tell apart (`cli.argument` and `http.request` are both `user_input`) are one label here too: an item of either without the check leaves the value unchecked.

```yaml example
model: example/checked-source
language: go
labels:
  checks: [{name: example/check.hex, means: "hexadecimal of a fixed length"}]
entries:
  - field: example.com/app/ci.Commit.SHA
    value_from:
      - label: vcs.file_content
        already_checked:
          - {label: example/check.hex, guaranteed_by: "the platform computes the SHA; no user writes it"}
```

```yaml example
rules:
  - extend: command_injection
    add:
      not_reported_when_checked: [example/check.hex]
```

- **`already_checked` or `value_from: none`?** `none` says that the value is not from outside at all, and takes it out of every rule. `already_checked` keeps it a source, and hides it only from the rules that name the check: a rule that the guarantee says nothing about (a hex string is still a path or a host name) goes on reporting it. **When in doubt, write `already_checked`.**
- **Every item that makes the same place a source with the same label has to say it**, with the same checks, else the value is not checked: an `extend` of another file, a built-in row you `extend`, or two `match: implementations` rows that meet on one method. The built-in source labels are one label to the analysis but for `file.content`, so an item without it under `http.request` takes it from one under `vcs.file_content` too. To mark a source of a built-in row, replace the row (a `function:` row) or `cancel` it and write it whole. A row that wins over a broader one (a field over `T.*`, a function's parameter over its type) says it alone.
- A check for every rule (`checked.for_every_rule`) hides the value everywhere.
- Where another value without the check is joined to a checked one, or is assigned to the same variable, the finding stays.

## A rule file

```yaml example
rules:
  - extend: sql_injection
    add:
      not_reported_when_checked: [example/check.column]
      to_pair: {file_content: {used_as: [{function: example.com/app/db.Exec, at: arg0}]}}
  - rule: stored_to_log
    pairs:
      - pair: stored
        value_from: [{label: example/source.stored}]
        used_as: [{function: example.com/app/log.Print, at: args}]
```

- The id of a rule is the category of its findings. The built-in ones are `sql_injection`, `ssrf`, `path_traversal`, `open_redirect`, `command_injection`, `xss`, `css_injection` and `resource_name`. Where your rule and a built-in one meet at one place there is one finding: `category` is one of them and `categories` lists both.
- A pair's `value_from` is a list of labels (`http.*` is a prefix) or `{any_except: [...]}`; its `used_as` names labels, or a `function` with `at`. The analysis does not yet tell the built-in source labels apart, but for `file.content`: take all the others or none (`[{label: http.*}, {label: rpc.*}, {label: cli.*}, {label: vcs.*}, {label: archive.entry_name}, {label: validation.target}]`, or `any_except`). The output calls them `user_input`. Two rules at the same places have to take the same sources, so a rule of yours over the label `sql.statement`, `file.path`, `url.request_target`, `network.address` or `process.program` is refused while the built-in rows are read (the built-in rules take `file.content` too at some functions), and one over `http.redirect_location` has to take every source (`[{label: "*"}]`), and is refused in that form too when the pack `shelf`, `dart_frog` or `axum` is in. A rule over `process.arguments` takes `{any_except: [file.content]}`. One over `html.response_body`, `html.markup` or `css.response_body` takes that list of labels: `xss` and `css_injection` take no label of `labels.value_from`, which `any_except` would take. Extend the built-in rule instead, or name your own functions with `function` and `at`; at a function that a built-in rule already takes, take the same sources as it does there.
- `extend` adds `pairs`, `to_pair` (sources or uses to a pair that is there) and checks; `cancel` takes a rule out (the cases: `references/precedence.md`).
- `to_pair` is a mapping keyed by the name of the pair (not a list, and no `pair:` key); each value has `value_from`, `used_as` or both, written as in a pair. The built-in rules name their pairs `input` (taken by label) and, but for `xss`, `css_injection` and `resource_name`, `file_content` (`file.content` at named functions).

## Names

- `function` is the symbol in the output or in `rivus sites`: Go `import/path.Func`, `(*import/path.T).Method`. Without type arguments, a generic name means every instance. Write it without type arguments: a row of a generic function or type written with them (`lib.F[string]`) is not applied to it, and is listed in `summary.unmatched_rules` (a method of a generic interface and a parameter type are met as written where the program has that instance). Write a Go method by the name of the type that declares it, not by an alias of that type.
- A Rust or Dart name may be the public one (`pub use`, `export`) or the one at the definition.
- `match: implementations` (Go, a method of an interface) says it of every implementation in the project. A row of an implementation itself, bundled or yours, wins one kind of fact at a time, and the other kinds of the `match` row still hold (the kinds: `references/precedence.md`). The `match` row's `numeric_moves`, `reorders`, `shared_fields` and `store.read` go with its moves. For a generic type with an instance that implements the interface, the row is on the method for every instance, as a row written without the type arguments is, so a check it adds can also hide a finding of an instance that does not implement it.

## Models and dependencies

rivus reads the code of your dependencies too, but it looks for sources and sinks **only in the code of your project**. In a model, what says how a value moves (`moves`, `calls`) and `bodies` work inside a dependency as well. What makes a source (`value_from`) or a sink (`used_as`) does not: a call written inside a dependency is never one, whether the row is yours, built in or of a bundled pack, a pack that only a dependency's use brought in included.

So, for a library that wraps another one, or a framework that has no model (the names are those of a Go module `example.com/dep`):

| What your code and the dependency do | Finding? | What to write |
|---|---|---|
| Your handler gets `r` and passes it to the dependency, which reads `FormValue`, the query, a header, a cookie, the body or `PathValue` and returns it | yes | nothing |
| A middleware of the dependency puts a value into the context, and your handler takes it out | yes | nothing |
| The dependency's `ServeHTTP` gets `r`, wraps it in a `*dep.Ctx` and passes that to your handler | no | a source on the type: `value_from` with `as: parameter` |
| Your code passes an outside value to the dependency, which runs it (`dep.Run(v)` that calls `exec.Command`, a library that wraps SQL) | no | a sink on the function that your code calls: `used_as` |

A source for the parameters of your handlers that take the wrapper:

```yaml example
model: example/wrapper-source
language: go
entries:
  - type: "*example.com/dep.Ctx"
    value_from: [{label: http.request, as: parameter}]
```

A sink at the wrapping function:

```yaml example
model: example/wrapper-sink
language: go
entries:
  - function: example.com/dep.Run
    used_as: [{label: process.program, at: arg0}]
```

The same way, where a function of the dependency reads an outside value by itself and returns it to you, put `value_from: [{label: ..., at: result}]` on the function that your code calls, not on what it calls inside.

The last two lines of the table hold for Dart and Rust too (the type is written like `package:dep/dep.dart#Ctx` or `dep::Ctx`, the function like `package:dep/dep.dart#run` or `dep::run`).

What counts as your project, not as a dependency:

- Go: the main modules (those of `go.work` too) and a module that a `replace` of `go.mod` points to a directory, unless `-dep-dir` names it.
- Dart: the packages under the analysed directory, and those under `-allow-deps-under`.
- Rust: the members of the workspace, and the path dependencies under the analysed directory.

`summary.dependency_sites` of the output says that dependencies were read and not searched (`references/output.md`).

## Bodies that are not read (`bodies`)

A function of the project is analysed from its body even when it has a row: in a direct call the flows of the row are added to those of the body, so `moves: none` alone takes no flow of the body away (`summary.unmatched_rules` lists it with `body_read`). `bodies` says that your rows are all there is to know.

A function of a dependency needs no `bodies` for that: where it has a row that says how values move or checks them (`moves`, `calls`, `adds_check`), a call takes the rows only. Neither its body nor the notes of its body are used, unless `bodies.read_anyway` names it.

```yaml example
model: example/replace
language: go
library: {module: example.com/app/gen}
bodies:
  default: replaced_by_rows       # everything of library
  reason: "generated code, modelled by the rows"
  read_anyway: [{function: example.com/app/gen.Keep}]
  replaced_by_rows: [{function: example.com/app.normalize}]   # one function, or {type: ...}
entries:
  - function: example.com/app.normalize
    moves: [{from: arg0, to: result}]
  - function: example.com/app/gen.Keep      # read all the same; these moves hold where it is not read
    moves: [{from: arg0, to: result}]
```

- **The findings and sources inside a body that is taken away are gone**, the project's own code too. Check what a function does first, and read `summary.replaced_bodies` afterwards (`references/output.md`).
- A function in `replaced_by_rows` needs a row in the same file, with `calls` or with `moves` that no check covers. `packages` narrows `default` (`PATH/...` is a tree).
- A replaced function with no row (also a closure made in a replaced function) is `unmodeled_library_call`. A closure that a replaced function returns is lost with it: keep such a wrapper in `read_anyway`. A function kept under a replaced library needs a row of yours with `moves` and no check.
- A function value given to replaced code that no row calls is noted as `func_value_into_dependency`; write `calls` for it.
- Through an interface or trait, each implementation gives what its body does, or if that was replaced, what its own rows say. A row of the interface method itself takes the place of the rows of the replaced ones.
- A line of yours in a model file that changes nothing is warned of on stderr, with the file and the line, and not refused: `library` without `bodies.default`, `bodies.reason` in a file that asks for no body to be left unread, and an item of `bodies.read_anyway` that is about no row in use that moves or checks a value and takes back no replaced type (a pack that this run did not load has no row in use).
- `-read-declared-bodies` reads every body, to compare.

## Giving them from outside

Files that another tool or an LLM made are passed to `-rules` the same way. Before giving them, check where they match with `rivus sites -rules`, read their checks and `bodies`, and find the functions with no model with `rivus models coverage` (`references/models.md`). The project's own files sit next to the code under analysis: read them too. Examples are in the repository's `testdata/go/rules.yaml` and `rules.rules.yaml`.
