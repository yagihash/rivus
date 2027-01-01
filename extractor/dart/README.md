# The Dart extractor of rivus

Reads Dart code with `package:analyzer` and writes the neutral IR
as JSON Lines.
The core reads it with `rivus analyze -ir` and `rivus sites -ir`.

```sh
cd extractor/dart
dart pub get
dart run bin/rivus_dart.dart path/to/package > package.jsonl
rivus analyze -ir package.jsonl -rules rules.yaml -no-builtin-rules
```

`dart run` compiles the analyzer again at every start (5 s or more). A compiled executable starts in a
fraction of a second and writes the same IR (`TestDartExeSameIR` compares them byte for byte):

```sh
rivus setup dart -source extractor/dart     # dart pub get --enforce-lockfile, then dart compile exe (about 10 s)
rivus analyze -v ./project                  # -v says that the compiled executable is used
```

It is kept under the config directory of rivus (`dart/<hash of lib, bin, pubspec.yaml, pubspec.lock>-<SDK version>-<os>-<arch>/rivus-dart`).
`rivus analyze` uses it when none is named (`-dart-extractor`, `RIVUS_DART_EXTRACTOR`; it comes before `rivus-dart` on PATH), and only
while the key still matches the source it was built from and the Dart SDK that is there; otherwise it says so and does not use it
(run `rivus setup dart` again). The Go tests compile it themselves, once per run, so `RIVUS_DART=dart go test ./cmd/rivus` uses it;
`RIVUS_DART_FROM_SOURCE=1` keeps `dart run`.

The libraries the code imports (`package:` dependencies and what they import, not the SDK) are
read too, and their functions are marked `dep`: `rivus analyze` keeps the ones that the code
reaches, so that a flow is followed through a dependency instead of guessed at. `--no-deps`
leaves them out, and `--own-packages-only` reads the project's own packages (and the dependencies named with `--read-dep`).

The files that a package's build does not ship are not read: `test/`, `integration_test/`, `benchmark/`,
`tool/` and `example/` of each package (a directory with a `pubspec.yaml`; a `lib/src/test/` is code of the
library). The dependencies are followed from the code that is read, so a package declared under
`dev_dependencies` that no shipped file imports is not read either. The stream says how many files and
packages were left out (`tests_skipped`). `--include-tests` (like `rivus analyze -tests`) reads them all.
A shipped file that imports one of them reads it, as a dependency.

The package needs its `dart pub get` done (and `build_runner` if it has generated
code): that is what makes `package:` imports and `part` files resolve.

`-C` may point at one package, or at the parent of several (no `pubspec.yaml` above them). In the second
case a dependency is resolved by the `package_config.json` of the package that imports it, so its functions
are named by `package:` URIs as with one package. A dependency that is still not (a `file:` URI), or that two
packages of the tree read in different versions (the functions would have the same IDs), is said in
`summary.unread`; point `-C` at one package, or run `dart pub get` in each package.

Test: `RIVUS_DART="dart" go test -run TestDartExtractor ./cmd/rivus` (or
`RIVUS_DART="mise exec dart@3.14.4 -- dart"`). The sample is `test/sample`: every
flow the annotations (`@source(tag)`, `@sink(tag)`) declare is found, and no sink
marked `@sink(none)` is reached.
`cd extractor/dart && dart test` runs every test file that `dart_test.yaml` lists (all of `test/*_test.dart`;
`test/smoke_test.dart`, for one, runs the extractor on the sample and checks the JSON Lines it writes).
The sample needs `dart pub get` first. `dart_test.yaml` lists the files, because the other packages under `test/` are inputs, not tests,
and `test/dart_test_yaml_test.dart` fails when a `test/*_test.dart` is left out of the list.

## Exported names

A package shows its API by a library of its own (`package:lib1/lib1.dart` with `export 'src/req.dart';`), and the code is named where it is
declared (`package:lib1/src/req.dart#Req`). For each name that a library exports from another one (`show`, `hide` and exports of exports
applied, the SDK left out), the stream has a `type_alias` record, public name to declared name (the record that the Rust extractor writes
for `pub use`). `rivus` reads the rules through them, so a row written for the library people import finds what one written for the
declaration does; the rules of `rivus/dart/*` are not changed.

## Symbols

The model and rule files name Dart things as `<library uri>#<Type>.<member>`:

| thing | symbol |
|---|---|
| top level function, variable | `package:app/a.dart#parse` |
| method, getter, setter, field | `package:app/a.dart#Request.url` |
| constructor | `package:app/a.dart#Request.new`, `...#Request.fromJson` |
| closure | `<enclosing function>$1` |

Field entries use the same form (`field: package:app/a.dart#Request.url`).

## How Dart is lowered (what is decided)

- Variables are mutable locals. A variable that a closure captures **and** that is
  assigned after its declaration lives in a cell (`alloc`, `load`, `store`); the cell
  is what the closure captures.
- A call that may throw, inside a `try`, ends its block, with an edge for the
  exception and one for the continuation. `finally` is copied once for every way out.
- `await` (and each step of an `await for`) ends the block with an ordinary edge and marks it `suspends`, and `await` sets the
  `await` flag of the call it waits for. A call that is not awaited has not run what its `async` function writes after it may
  suspend, so those writes take nothing away from the caller.
- `await` adds no instruction: the value that is waited for is the result. A `Future<T>` (and a `FutureOr<T>`) therefore has the
  class of `T`, so that an object keeps its fields wherever it is put, and a write through what was waited for is seen through
  the `Future`. Where `T` names no class (`dynamic`, `Object`, a type parameter without a bound), the `Future` is `other` and the
  engine reads and writes it as a value of no class (in both places a value is kept), as it does a `dynamic`.
- `&&`, `||`, `?:`, `??` are control flow, joined in a local.
- String interpolation is a chain of `+` of the constant parts and the expressions.
- A named parameter is placed after the positional ones, **by name** (so that a method
  and its overrides line up). A call leaves out what it does not pass. The call has `arg_names`, parallel to the
  operands: the name of each named parameter (`""` for the others), also for one that the call leaves out. A model row's
  `named.kind` finds the operand by it.
- A class instance is a `pointer`; `List`, `Set`, `Map`, `Iterable` are `container`.
- Calls on an instance go through the receiver (`dynamic`), with the candidates found
  by class hierarchy analysis over the code that was read.
- Patterns (`switch`, `if-case`, destructuring, switch expressions) are tests on the
  value, reads of its parts (`field_load`, `index_load`) and the variables they bind.
  Records are values with fields `$1`, `$2`, ... and by name.
- A constructor is a function that allocates the object, sets the fields
  (initializers of the class, `this.x` parameters, the initializer list) and returns it.
- `for (x in xs)` is `iter.start` / `iter.next` (the symbols of the engine).

## Models

The built-in models `dart-*.yaml` (`internal/model/builtin/models`) cover `dart:core`,
`dart:convert`, `dart:io`, `dart:html` and, for `package:shelf`, `package:http` and
`sqflite`, the sources and the sinks. An SDK library that others export is named by the
one people import (`dart:_http` is `dart:io`).

## Not done

- **Field initializers** of an enum are set by the constructors it declares (an enum that declares none gets
  none; its fields are const, so they hold no data of the program). The initializers of a mixin are set by the
  constructors of the class that uses it when the mixin is in the same file; a mixin of another file says
  `unsupported`.
- A pattern's shape tests (the length of a list, whether a key exists) are not made; the
  type test of an object pattern and the constants are.
- **Calls through function values**: the core finds the functions that flow to the value
  through copies, φ functions and the arguments of the callers of the parameter. A
  function kept in a field or a list is not found. A closure found from another function does not get
  the values it captured (they carry nothing); one made in the function that calls it does. When the called value has
  a function type (`final Op f = o; f(1)`), the call carries it (`func_type` of the callee), and a `func_type` record
  (`id`, `funcs`, `not_subtype_of`) says which functions used as values have a type that is not a subtype of it: the
  core leaves those out (`lib/functypes.dart` says which types get a key).
- **Streams**: what a generator (`async*`, `sync*`) yields is collected in its result, so
  `await for` and `for` over a call of it see the values. A stream passed through a
  `StreamController` is modeled (`dart-async.yaml`); `Stream.listen`, `Future.then` and the
  callbacks of `Iterable` (`forEach`, `map`, `where`, ...) are called with what the receiver holds by the `calls:` rows of the models (`dart-core.yaml`, `dart-async.yaml`), not by the extractor.
- **Named parameters** of an override that adds one the base does not have may shift
  the others (by name, the usual case lines up).
- **Dependencies** are read by default (`--no-deps` leaves them out; `dart:*` is not read): calls into a
  package are followed instead of guessed. Where a dependency is, is said by `.dart_tool/package_config.json`,
  which is part of the project and is not trusted: it can point at any directory. What is under the project, the
  pub cache (`PUB_CACHE`, or `~/.pub-cache`), the SDK that runs the extractor and the Flutter that holds it
  (`FLUTTER_ROOT`) is read; anything else is left out and the stream says so (a `load_error` that names the
  directory, `unread` set, its message starts with `dependency_not_allowed`: rivus reports it in `summary.unread` and on
  the standard error). `--allow-deps-under DIR` (repeatable; `rivus analyze -allow-deps-under DIR`) reads the packages
  under `DIR` too: a monorepo whose packages are siblings of the one that is analysed needs it.
- `--own-packages-only` (`rivus analyze -own-packages-only`): only the project's own packages have their files resolved
  and lowered: what is under the project, and the packages under `--allow-deps-under`. `--read-dep package:<name>`
  (repeatable; `rivus analyze -read-dep`) adds a named dependency. Imports are still followed through the others, so a
  named package behind one that is not named is found. Each dependency left out is a `dep_not_read` record with its
  `package:` name; a name that `package_config.json` does not have stops the extractor. A flow that went through the body
  of a dependency disappears unless a model covers it (a protobuf message is followed by the `dart/protobuf` pack that
  rivus bundles).
- `--body-replaced package:<name>` (repeatable; `rivus analyze` passes the packages that the model files and
  `-body-replaced` declare): the models stand for the package, so its files are not resolved or
  lowered and the stream has no function of it. The library is still built (the declarations and the types of the
  package are what the code of the project is resolved against), and the stream has what the code asks of it: the class
  hierarchy (`type`), the candidates of dynamic calls, and the constructors that have something to do, made from the
  elements, not from the files. A `body_not_read` record (`unit`, `functions`) says how many functions the package
  declares. A name that is no package of the dependencies does nothing.
- `--body-rowed package:<name>` (repeatable): a package whose functions rows of rivus may stand for. It is read and
  lowered as any dependency, and rivus leaves out the functions that have a row afterwards. One difference: an external
  constructor, which has no body to read, is not written, so a call of it stays a call into a library. `rivus analyze`
  passes it only with an internal option that no flag sets.
- `--row-signature <symbol> <signature>` (repeatable): the function type that a row writes for a symbol
  (`lib/signature.dart`). What the program says of each is written on the standard error, one line
  `rivus-row-signature: {"symbol":…,"signature":…,"result":…,"actual":[…]}` each; `result` is `match`, `mismatch`
  (`actual` has the types of the function), `notFound`, `typeErrors` (a type of the function does not resolve) or
  `unreadable` (not a function type). rivus passes it for the signed entries of the model files.
