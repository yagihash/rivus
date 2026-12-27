# Rules: your own sources and sinks

rivus has the rules of the standard library and of some libraries built in. A project writes its own entry points (functions that wrap a request), its own sinks, and the models of the frameworks it uses.

## How to put them in

- `<the analysed directory>/.rivus/rules/*.yaml`: read with no flag (in name order; the names read are printed on standard error; symbolic links and files that are not regular are refused).
- `-rules file.yaml`: adds one (it can be repeated).
- `-rules builtin:name`: puts in a pack that rivus bundles (the model of one library) even when the program does not use it (with the language, as in `builtin:go/gin`, it narrows to one). `-rules-exclude builtin:name`: takes off a pack that comes in by itself.
- `-no-project-rules`: do not read `.rivus/rules/`. `-no-builtin-rules`: do not read the built-in rules (the automatic packs stop too; a pack named with `-rules builtin:name` still comes in). `-no-builtin-sources-sinks`: take off only the built-in sources and sinks (to try with your own sources and sinks alone; the other sections are read).
- `-deterministic-only`: do not use the rules that an LLM decided (`origin: llm`).
- The list of the rules read is `rules` of the output. One file is one YAML document, and a field it does not know is an error.

Before analysing, check what matches with `rivus sites -rules file.yaml ./...` (fast).

```sh example
rivus sites -rules rules.yaml -rules rules.rules.yaml ./cases/hello
```

## Bundled packs

A pack holds the model of one library (sources, sinks, propagators and so on) in the same form as rules. The standard library and the models that carry a value as it is are built in, and what is specific to a library is a pack.

What to add: libraries that many projects depend on, such as widely used general web frameworks and database drivers. Do not add a pack each time you try real code. A library or an entry point of that project alone goes in `.rivus/rules/`.

The bundled packs, by name:

- Go: chi, echo, gcp, gin, go-github, grpc, otel-contrib, sqlx, storage, validator, validator-v9
- Dart: dart_frog, dio, gcp, github, googleapis_auth, grpc, protobuf, shelf, shelf_router, sqflite, sql
- Rust: actix-web, axum, google-cloud-storage, grpc, octocrab, web

How to use:

- Automatic: when the program read uses a library, its pack comes in. Using means that the project's code, or the code of a dependency whose body was read, calls a function of that library, holds its type, or (for a driver imported with a blank import) the function is in the program. An indirect dependency (a template engine or an SQL driver through a framework) also comes in if the framework's body was read. The same for go.work and a go.mod in a lower directory. The manifest (go.mod, pubspec.yaml, Cargo.toml) is not looked at. The pack of a library that is only declared and not used does not come in (it would match nothing). With the settings that do not read the bodies of dependencies (`-no-deps`, `-dep-depth`, `-body-replaced`), a call inside a body that was not read cannot be seen, so the pack of a library beyond it does not come in. The version comes from the go build, pubspec.lock and Cargo.lock (it does not go to the network). No flag is needed.
- Take off: `-rules-exclude builtin:name` (it can be repeated). To stop all the automatic ones, `-no-builtin-rules`.
- Put in by name: `-rules builtin:name`. It comes in even when the program does not use it. It comes in with `-no-builtin-rules` too.
- Replacement packs: a pack that has no source and no sink but declares packages or types as replaced (`body_replaced_packages`, `body_replaced_types`) stands for the code of a library, whose bodies are then not read (the rows of the pack say what a call does). It comes in by use like any pack, but only when the version in use is in its `verified_versions`: with another or an unknown version the bodies are read as without the pack, `summary.packs.not_loaded` has `version_outside_verified` or `version_unknown`, and stderr says so (`-rules builtin:name` does not override this). To read the bodies again: `-rules-exclude builtin:name`, `-read-declared-bodies`, or a row of your own with `reads_body: true` (for that function). `bodies_replaced` of `loaded` is the number of functions it left out.
- Where to read: `summary.packs` of the output (`references/output.md`). The `how` of `loaded` is `auto` or `explicit`. When `outside_verified_versions` is `true`, the version in use is outside the range the pack was checked for: it is in, and whether its rows fit has not been checked. `excluded` is the packs taken off. `not_loaded` is why the pack of a library the project names did not come in (`no_use_in_program`, `beyond_read_depth`, `excluded`, and for a replacement pack `version_outside_verified`, `version_unknown`), and `beyond_read_depth` is a sign that it may be used beyond a body that was not read (dropping `-no-deps`, `-dep-depth` or `-own-packages-only` checks it, or naming the library with `-read-dep`). `used_in` of `loaded` says whether the user is the project (`project`) or a dependency (`dependency`). `deps_unread` has two kinds of row. A `{lang, file, reason}` row is a lock file that could not be read or was not there, so the versions of that language's libraries are not known (the pack comes in by use, and `range` becomes `unknown_version`). A `{lang, module, reason}` row is a module of a loaded Go pack that go.work replaces (a `replace` in `go.work`, in the single or the block form): the version the build names may not be the code that is read, so its `range` is not to be trusted.

## The form

```yaml example
ruleset: example/myproject@1

sources:
  # the return value of a function is a source
  - symbol: example.com/app/req.Param
    labels: [user_input]
  # an argument that a framework passes is a source (from 0; the receiver is not counted; recv: true for the receiver too)
  - kind: param
    symbol: example.com/app/web.Handle
    params: [1]
    labels: [user_input]
  # every argument of a function that takes a value of this type is a source (Dart: also what is received of this type from a `Stream`: `await for`, `first`, `toList`, ...)
  - kind: param_type
    type: "*net/http.Request"
    labels: [user_input]
  # siblings: true also makes the String arguments of a function that takes that type sources (the path argument of dart_frog's onRequest(RequestContext, String id)).
  # siblings_func narrows the functions to add with a pattern of the symbol (* is any text). Only kind: param_type takes it
  - kind: param_type
    type: "package:dart_frog/src/_internal.dart#RequestContext"
    siblings: true
    siblings_func: "*/routes/*#onRequest"
    labels: [user_input]
  # every field of this type is a source
  - kind: field
    field: example.com/app/models.Comment.*
    labels: [stored]

sinks:
  - symbol: example.com/app/db.Exec
    args: [0]
    category: sql
  # without args, all the arguments. Without accepts, it reacts to any label
  - symbol: os/exec.Command
    category: command
    accepts: [user_input]

sanitizers:
  - symbol: example.com/app/clean.Path
    drops: [user_input]

propagators:
  # argument 0 of the call reaches the return value (a function with no model breaks the flow without this)
  - symbol: example.com/app/strs.Join
    flows: [{from: arg0, to: result}]
```

- Sections: `sources`, `sinks`, `sanitizers`, `propagators` (how a function carries a value; `from` / `to` of `flows` are `recv`, `arg0`, `args`, `result`, `results`, and for Go `varargs` and `vararg0`). Besides these, `globals` (`holds: nothing` and the like), `config_reads` (functions that read configuration. When tracing where a value used for a branch comes from, it stops at that call and gives a `config_read` note. A row of `config_reads` alone is not a model of the call (write the flow of the result in a row of `propagators`; the built-in ones are `pure: true` for environment variables and flags, and for the path argument of a function that reads a file they flow from the argument to the result with `flows`). `config_read` does not appear for where a sink's argument comes from. `origin` and `rationale` can be written as in the other sections), `runs` (a row says what a library function runs in that call; it is not a model of the call. `runs: receiver`: the body of the `sync*` / `async*` that is the receiver, in Dart: `toList`, `forEach` and so on. Rust: `type_impl` (`trait` and `method` name the impl of the type argument that the call runs, as `std::mem::drop` runs `Drop::drop`), `converts_error` (`trait`, `method` and `methods`: the call of a method of the trait `symbol` converts the error with the `From` impl), `held_closures` and `given_closures` (`methods`: the methods of the trait `symbol` that run the closures the receiver holds, or that the call is given). These take no `at`, `format` or `methods` besides what is said here. `operands`, `chain` and `methods` (with `at`, `format`, `methods`) are for the built-in `rivus/go/runs` only: the Go extractor reads no other file, so a rule file that has one is refused when it is loaded, with the row and the reason), `body_replaced_packages` and `body_replaced_types` (do not read the bodies of packages or of the methods of types, and replace them with models, below), `replaces_bodies` (the rows of the file also stand for the bodies of the project's own functions, below), `verified_versions` (the versions the model was checked for).
- Go variadic parameters: `vararg0`, `vararg1`, ... are the places of the variadic arguments, counted from 0, and `varargs` is every one of them (in `from` and `to`; `argN` is the parameter, so `argN` of the variadic one is the whole slice). `to: varargs` writes where the arguments point: `{from: arg0, to: varargs}` is the built-in row of `fmt.Sscanf`. A sink names them with `varargs: all` or a list, such as `varargs: [0]` for the condition of `db.First(&u, cond, values...)`; with `varargs`, leave `args` out unless other arguments are sinks too. When the places cannot be told apart at the call (`f(x...)` with a slice made elsewhere), every element is taken and a `model_approximation` note says so. They do not go with `keep_shape`, `alias`, `same_shape`, `channel`, `field` or a part (`.value`, `[]`), nor in `calls`. Dart and Rust have no variadic parameters.

```yaml example
ruleset: example/finder@1
sinks:
  - symbol: (*example.com/app/orm.DB).First
    varargs: [0]
    category: sql
```

- A flow may name a part of a value: `to: recv.value`, `to: argN.value`, `to: result.value` and `to: result[].value` write the data to a part of its own named `value`, held apart from the value as a whole, and `from: recv.value` (or `argN.value`) reads only that part. Use it for a value that a type holds but does not print (an error that holds the value that was rejected). A name is letters, digits and `_`; `content`, `Some`, `Ok` and `Err` are not names of a part. `keep_shape`, `same_shape`, `alias` and `channel` do not go with a part.
- A flow from `args` may say how it reads the operands of the Go type `error` (`error_operands`). `bare` reads their text without the named parts, as the built-in rows of `fmt.Sprint*` and `fmt.Fprint*` do; a sink on a symbol with such a flow reads its `args` the same way (`fmt.Fprintf` to a response). `parts` carries only those parts, to a named part of the destination (`to: result.wrapped`), as `fmt.Errorf` does so that `errors.As` still finds them. An operand is told apart only when the arguments are written at the call, not passed on as `args...`.
- A flow with `keep_shape` from an argument that is an interface may say `through_pointer: true`: what the pointer in the interface refers to is read too, as a type assertion reads it (the built-in row of `errors.AsType`). It goes with one result (`to: result` or `resultN`): `argN`, `recv` and `results` are refused.
- A flow may name the part of the receiver that an argument picks: `recv[argN]` in `from` or `to` (`{from: "recv[arg0]", to: result}` for a generated getter `$_getSZ(i)`, `{from: arg1, to: "recv[arg0]"}` for the setter `$_setString(i, v)`; quote it in YAML flow style). When `argN` is a string or integer constant at the modelled call, it is the part of that value, held apart from the other parts, as the cell of a constant key of a map is. Otherwise (also a constant that reaches the call through a parameter) it is every part (`recv[]`). A row that reads or writes `recv` still reads every part and writes the whole. Give it only to functions whose arguments name the parts in the same way: an accessor that takes another name for the same part (a protobuf tag number, not the field index) writes and reads `recv[]`. `alias` does not go with it.
- The form of `symbol`: for Go, `import/path.Func`, `(*import/path.T).Method`. A method of a generic interface or type, and the `type` of `param_type`, is written without type arguments and then names every instance that the program has (`(path.Stream).Recv`, `(*path.Req).Value`, `*path.Req`; also through a type alias); written with all of them, `(path.Stream[path.Msg]).Recv`, it names that instance only, and the rows of both are applied to it. Dart and Rust names go in the same field (copy the `symbol` of the output, or the output of `rivus sites`, as it is).
- A Rust rule may be written with the public path that the crate shows (including the alias of `pub use`: `axum::extract::Query`). The names of the output (the functions and types on a finding's path) are the names at the place of definition (`axum::extract::query::Query`); the extractor gives the alias to the public path, and rivus reads the rule's name as that. `extern crate`, `extern crate as` and a rename by Cargo's `package =` all become the crate's own name (`lib1::Req`). When you copy a name of the output into a rule, it can be used as it is.
- A Dart rule may also be written with the name that the library shows with `export` (`package:lib1/lib1.dart#Req`). A name that `hide` or `show` keeps out is not a public name, and the rule appears in `summary.unmatched_rules`. It may also be written with the name of the output (the name of the library of definition).
- `match: implementations` spreads an interface method to all of its implementations (the limit is `max_implementations`; the number expanded is `expansions` of the output).
- When a sink points to a part of a value only: `field: A.B` (`[]` is an element) or `parts`. A named argument (Dart) is `named`.
- To take a sink off by a constant entry of a map argument (Dart): `unless_arg_entry`. If the map argument (`named: headers` or `arg: N`) has an entry of `key` and its value is a constant that is one of `values`, the call is not a sink. `ignore_case: true` ignores the case of the key, and `media_type: true` ignores `; charset=...` and the case of the value (write `values` in lower case; `*+json` is a value with the same ending). What is read is only a map literal written in the call's argument, and a top-level map literal that is not assigned again. A map that comes from an argument or from a function's return value, and one whose key or value is not a constant, stays a sink. An example (xss of the built-in shelf `Response`):

```yaml example
ruleset: example/shelf-xss@1
sinks:
  - symbol: package:shelf/src/response.dart#Response.ok
    args: [0]
    category: xss
    unless_arg_entry:
      named: headers
      key: content-type
      ignore_case: true
      media_type: true
      values: [application/json, "*+json", text/plain]
```
- To take a sink off by a constant header set earlier in the same function (Go): `unless_header_set`. `recv: true` (or `arg: N`) is the response object, `via` is the method that takes the header map from that object, `set` is the method that writes `(key, value)` to that map, and `key` and `values` (`ignore_case` and `media_type` as in `unless_arg_entry`) are the values to take off. Only when a call that Sets `key` to one of the constant `values` always runs (dominates) before the sink's call, and there is no other call (of another function) that is given the object or the header between and before, the call is not a sink. If `seal` (optional; `WriteHeader` in the built-in) is written, a call of it that is after the Set (on a path where the Set always comes first) is not counted as a call in between (the header at that time is sent and fixed, and Content-Type does not change). A call of `seal` before the Set, or on a path where the Set is not first, leaves the sink as before. A Set in another function, a conditional Set, a value that is not a constant, and a form where a call that is not a write with the same condition as the sink comes in between, stay a sink. Where the sink has a `when_arg_type` and the response is received as another type (an `io.Writer`), the writer is followed back inside the function to the responses it can be (conversions, variables, merges, closures that only write to it), and the header must be set on every one of them. If it may also be a value made elsewhere (a parameter, a field, a result), the sink stays, and a finding through it has a `dynamic_dispatch` uncertainty. Where the writer is a parameter of the function that has the sink, the header is read in the caller that gives the response: a Set that always runs before that call takes the sink off for that caller. An example (xss of the built-in `net/http` `Write`):

```yaml example
ruleset: example/net-http-xss@1
sinks:
  - symbol: (net/http.ResponseWriter).Write
    args: [0]
    category: xss
    unless_header_set:
      recv: true
      via: (net/http.ResponseWriter).Header
      set: (net/http.Header).Set
      key: content-type
      ignore_case: true
      media_type: true
      values: [application/json, "*+json", text/plain]
```
- To take a sink off by a constant of an API that passes the Content-Type as an argument (Go): `unless_arg_value`. If the argument `arg: N` is a constant that is one of `values`, it is not a sink (`media_type` is the same). A value that is not a constant stays a sink. An example (the built-in gin `Context.Data`):

```yaml example
ruleset: example/gin-data@1
sinks:
  - symbol: (*github.com/gin-gonic/gin.Context).Data
    args: [2]
    category: xss
    unless_arg_value:
      arg: 1
      media_type: true
      values: [application/json, text/plain]
```
- The premise of the conditions that take an xss sink off by Content-Type (`unless_header_set`, `unless_arg_value`, `unless_arg_entry`): types such as `text/plain`, `text/csv`, `application/octet-stream` and `application/json` (and `*+json`) are taken as types that today's browsers do not interpret as HTML. The sniffing of old browsers is not looked at. Whether `X-Content-Type-Options: nosniff` is set is not looked at either (it is taken off even when it is not set). The number of calls taken off appears in `summary.sinks_suppressed_by_condition` (`references/output.md`), so pass on this premise and read that number.
- Every `ssrf` and `open_redirect` sink (built-in, pack or your own rule) has one condition that no rule writes, in Go and Dart: a call is not a sink when the constant text in front of the value names the host, `http`, `https`, `ws` or `wss`, `://`, a host, then `/`, `?` or `#` (`"https://api.example.com/users/" + name`, `'$api/users/$id'` with a `const api`, `fmt.Sprintf("https://api.example.com/%s", name)`, the same inside `Uri.parse`). The value cannot change where the request or the redirect goes. It stays a sink with no `/`, `?` or `#` after the host, a value inside the host, a relative or `//` URL, another scheme, a beginning that is not a constant (a parameter, a field, a Go variable, the result of a call, a `string` of a `[]byte` or `[]rune`), a URL built in another function than the call, or one built by `url.URL` or `Uri.https`. What it says is about the host only: `../` in a path, or a query parameter that the server follows, is not looked at. These calls count in `summary.sinks_suppressed_by_condition` with `reason: fixed_url_host`.
- A rule can have `origin` (`human` and so on) and `rationale`. It appears in `models[].origin` of the output.

Examples are in the repository's `testdata/examples/rules/` (such as `go-database-sql.yaml`, which makes a value read from a database a source) and in `testdata/go/rules.yaml` with `rules.rules.yaml` (a small model file and its rule file, for tests).

## Methods that a function calls on what it is given (`calls:`)

A row of `calls:` in a `propagators:` row says that the function calls something of its operands. `fn:` calls a function value (`{fn: arg0, with: [recv]}`). `on:` with `method:` calls a method, by name, of an operand, as the `accept` of a visitor calls `visitor.visitX(this)` (Go and Dart). `method:` without `on` is for Rust traits (the method of what the writer holds).

```yaml example
ruleset: example/visitor@1
propagators:
  # accept(v) calls v.visitLit(this) for the class LitImpl, v.visitNum(this) for Num, and so on
  - symbol: package:app/ast.dart#Node.accept
    calls:
      - {on: arg0, method: "visit{Self}", self_strip_suffix: Impl, with: [recv]}
  # Validate(v) asks v for its value
  - symbol: example.com/app/check.Validate
    calls:
      - {on: arg0, method: ValidatorValue}
```

- `on` is `recv` or `argN`. `with` is what the method is given (from the operands of the call), in the order of its parameters. A row with `on` has no `fn`, `ret`, `throw`, `writes` or `mode`: what the method returns is not carried. Its `symbol` does not take `/v*`: write one row for each major of the module.
- `{Self}` in `method` is the name of the class (Go: the type) that declares the method that the call runs, as written there. `self_strip_suffix` takes that ending off the class name first (`LitImpl` gives `visitLit`). It needs `{Self}`.
- The methods are looked for in the type of the operand. Dart: the class and its subtypes, or what they get from a superclass, mixin or interface (every line of supertypes is followed to the first class that has the method, and all found are called). Go: the methods of the type (a value that is not a pointer does not have those of a pointer receiver); for a parameter of an interface type whose value is not seen, those of every implementation of the interface. That last one needs the Go code to be loaded (with `-ir` only the values of a concrete type are found).
- Only methods of the code under analysis are called. When no method has the name, nothing is called, an `unresolved_callee` uncertainty says it (the detail starts with `calls_on_unresolved:`), and `summary.calls_on_unresolved` counts the calls. The types of the parameters are not used to guess, and not every method is called.
- As any row of `propagators`, it stands for the body of a function of a dependency that it names, and takes the place of the default that rivus applies to a package whose body it does not read. A function of the project is analysed from its body as well ("Rows that stand for a body").

## Roles of library functions (`roles:`)

A `roles:` row says which part of a family of functions a library function plays. It is not a model: a role row gives the function no source, sink or propagator. Give it one with a `propagators:` (or source or sink) row as usual, as the `dart:async` pack does for the same symbols. Today only Dart's `StreamController` analysis (a controller made with `sync: true` calls its listeners inside `add`) reads roles, so a row has no effect on Go or Rust code. A rule file of your own may write `roles:` as well as the built-in packs (`origin: builtin` is the only thing a file from outside cannot say); the built-in rows are in the `dart:async` pack.

```yaml example
ruleset: example/stream-roles@1
roles:
  - symbol: dart:async#StreamController.new
    role: controller_new
    sync_arg: sync
    order_args: [onListen, onCancel, onPause, onResume]
  - symbol: dart:async#StreamController.add
    role: controller_add
```

- `symbol` and `role` are required. `role` is one of `controller_new` (the call makes a controller), `controller_add` (adds an event to the receiver), `stream_listen` (registers the callback that is the first argument), `subscription_pause` (stops the receiver subscription from calling its callback) and `subscription_replace` (replaces its callback).
- `controller_new` needs `sync_arg` (the named argument that makes the controller call its listeners in `add`), and may have `order_args` (callbacks that change the order of the calls: a controller given one is not read). The other roles take neither. Another value of `role` is an error when the file is read.

## Bodies that are not read (`body_replaced_packages`, `body_replaced_types`)

A declaration says that the models stand for the code of a whole package or type: a call of one of its functions is the model's row when there is one, and `unmodeled_library_call` when there is none. `reason` (what was checked) is required and is shown in the summary.

```yaml example
ruleset: myapp/replaced@1
body_replaced_packages:
  - {package: example.com/app/gen/..., own_code: true, reason: "generated code, modelled by the rows"}
body_replaced_types:
  - {type: "example.com/app.Client", own_code: true, reason: "a wrapper of the HTTP client"}
```

- Without `own_code: true`, a declaration is of the dependencies only: the code of the project is read, except that a Go package of the project outside the patterns given to `rivus` is left out by `body_replaced_packages` as a dependency is (and listed with `functions_declared`). With it, the code of the project is left out too (and the dependencies it names are still left out). `own_code` is for your own rule files; the built-in rules and packs cannot say it.
- `package` is the import path of a Go package, `package:name` of a Dart package, a Rust crate; `PATH/...` is it and what is under it.
- `type` is `pkg.T` (Go), `package:name/file.dart#C` (Dart) or `crate::T` (Rust; a module of that path is taken too). It takes the methods the type declares, with a pointer receiver or not, and their closures; in Dart, the constructors too; in Rust, the trait impls for the type. A method got by embedding or inheriting is the method of the type that declares it. A Rust tuple constructor is not taken.
- A function with a `reads_body: true` row is read although a declaration names it.
- A function value handed to a replaced package or type that no row calls (as an argument, or in a field of a struct or an element of a slice that is handed over) is noted as `func_value_into_dependency`: a flow in which the library calls it is not followed. Write a row that says it calls it (`calls`), or read the bodies. In Go, a struct that another function made and returned is not looked into, so a function in it is not noted.
- What was left out is in `summary.body_replaced_packages` and `summary.body_replaced_types`. With `own_code`, `summary.replaced_bodies` counts what the project's code lost: the functions, with and without a model row, the sinks they had and the functions that only they reached (`references/output.md`). A declaration of yours that named no function is in `summary.body_replaced_unmatched` and warned on stderr (a mistyped name, or code of the project without `own_code`). Sinks and sources in code that was left out are not in the result: say so before "no finding".
- A call through an interface, an abstract class or a trait takes the rows of the implementations that were left out, as said below for `replaces_bodies` ("A call through an interface").
- `-read-declared-bodies` reads every body, to compare.

## Rows that stand for a body (`replaces_bodies`)

A function of the project is analysed from its body even when a model has a row for it, so it costs what its body costs. A file with `replaces_bodies: true` says that its rows that say what a function does are all there is to know of the function: the body is not analysed. It is for the rule files of the user (`-rules` and the project's), not for built-in rules and packs (refused when loaded). The default is unchanged.

```yaml example
ruleset: example/replace@1
replaces_bodies: true
propagators:
  - {symbol: example.com/app.normalize, flows: [{from: arg0, to: result}]}
  # an exception: the row applies and the body is read too
  - {symbol: example.com/app.keep, pure: true, reads_body: true}
```

- A row stands for the body when it is a row of `propagators` with `flows`, `numeric_flows`, `pure` or `calls`. Rows of `sources`, `sinks`, `sanitizers`, `globals`, `config_reads`, `roles` and `runs` do not: a function with only those rows keeps its body. When a function has both, the body goes, and the other rows apply at the call as before. A function of a dependency that such a row names is left out too.
- **What is inside a body that is taken away is gone**: the findings at the sinks in it (and in the closures made in it) disappear, and so do its sources. Check what the function does before writing the row.
- A call of the function is the row. A function with no row whose body is gone (a closure of a function taken away) is an `unmodeled_library_call`, as a call into a dependency that is not read.
- Name the function by its `symbol` in the output or in `rivus sites` (Go methods: `(*path.T).M`; a generic function, or a method of a generic type or interface, without its type arguments names every instance). A closure has the name of the output (Go `path.F$1`); the number follows the order in which the closures are written, so it moves when the source does. `match: implementations` (Go) takes away the bodies of all the implementations in the project. `flows_unless_body` means the body where there is one, so in such a file it needs `reads_body: true` (an error otherwise). A row of the name with `reads_body: true`, in any rule file of yours (with or without `replaces_bodies`; not a built-in one or a pack), keeps the body, also against `body_replaced_packages` and `body_replaced_types`.
- **A call through an interface** (a Dart abstract class, a Rust trait; also a method held as a value) reaches several implementations, and each is taken by itself: one whose body is read gives what its body does; one whose body was left out (by `replaces_bodies`, `body_replaced_packages` or `body_replaced_types`, of the project or of a dependency) gives what its own rows say (`flows`, `pure`, `calls`, sources, sinks, sanitizers); one that has no body and no row stays guessed, and the `unmodeled_library_call` note names it. The results are joined. **A row of the method of the interface itself comes first**: where it has a row of `propagators`, that row stands for every implementation without a body, and their rows that say what they do are not looked at (the bodies that are read are still added; a sink of an implementation's row is still a sink of the call). **The functions given to such a call** are taken to be called where nothing says otherwise: where the method has no row and every implementation without a body that the call reaches has a row of `calls`, those rows say which are called, and nothing is assumed beside them; where one of them has none, the assumption stays. `rivus sites` lists the sinks of these rows as `analyze` does.
- **A function that returns a closure** (a middleware-style wrapper): the closure goes with it, and in Go the call of what it returned was resolved to that closure, so it is an `unmodeled_library_call` and does not reach the function that was passed in, whatever the flows of the row say. The findings through it disappear; give such a wrapper `reads_body: true`, or no row.
- `summary.replaced_bodies` says what this took out of the project's own code: the number of functions (`project`, with and without a model row), the sinks their bodies had (`sinks`) and which functions they are (`top`, `all`); see `references/output.md`. Read it after writing such rows, to check that the sinks that are gone are the ones you meant.
- A named function that only the functions taken away reach is still analysed; `summary.replaced_bodies.reached_only_from_replaced` counts them.
- A row that met no function is listed in `summary.replaced_bodies.unmatched_rows` and warned on stderr. `-read-declared-bodies` reads every body, to compare.

## Giving them from outside

Rules that another tool or an LLM made are also passed to `-rules` in the same form. The `origin` of that file says who decided (`llm` can be taken off with `-deterministic-only`). `origin: builtin` can be said only by rivus itself (a file from outside is refused). Before giving them, check with `rivus sites -rules` where they match, and look up the functions that have no model with `rivus models coverage` (`references/models.md`).

A sanitizer takes the taint off a value that went through that function. The moment it is written in a rule, findings may disappear, so write a sanitizer after checking it (the project's rules sit next to the code under analysis, so when you read, look at their content too).

On a function of the project whose body is read, a sanitizer says only that its result is clean, and, in a direct call, what arrives at the places its `flows` write (`to`; a variadic one, and a writer named by its `.content`, as a whole; a named part such as `.value` covers no field): what the body returns and what it writes there is dropped. The sinks in the body and its writes to other places are reported.
