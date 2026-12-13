# rust-curated: accuracy regression for Rust (with answers)

A small crate (10 files, and the crate `shared` as a path dependency) of the shapes that matter for closures and
callbacks: `Fn`, `FnMut` and `FnOnce` parameters, `impl Fn` and `&dyn Fn` and `Box<dyn Fn>`, function
pointers, `map` and `and_then` of `Option` and `Result`, `?`, closures kept in structs, `&self` methods
given to a helper. It is the baseline **before** the helpers' summaries carry what a callback gives out; the
sample of the extractor (`extractor/rust/test/sample`) tests the extractor, this is a set of answers to compare
two states of the engine.

The marks are those of `bench/go-curated` (`@source(tag)`, `@sink(tag)`, `@sink(none)`, `@nosink(tag)`,
`@miss(silent)` / `@miss(<kind>)`, `@fp`; see `../go-curated/README.md`), and one more, for this language:

* `@noisy(N)` on a sink line: **N sources of other tags reach it, wrongly**, and no `@nosink` names them.
  Rust matches a call of a closure parameter to every closure of that type, so the closure that holds a sink
  is reached by whatever any caller of the helper gives (`run(|| sink(&a))` gets 6 foreign flows;
  `fire_and_forget(a, |x| sink(&x))` 40). They are counted, not named, and the test fails when the number
  changes (fewer is an improvement: write the new number). The sum is in the log of the test.

| file | what |
| --- | --- |
| `src/helpers.rs` | `transform`, `fire_and_forget`, `produce`, `run`, `twice` (FnMut), `apply_to` (generic), `via_inner`, `call_dyn`, `call_boxed`, `holder`, `Runner<F>`, `sink_with` |
| `pass_closure.rs` | a closure given to a helper, two callers; result, argument, capture, `move`, branches, FnMut called twice, `&dyn Fn`, `Box<dyn Fn>`, the sink as the callback's |
| `capture.rs` | a closure that writes or pushes to a captured variable; relays through the parameter, the capture, both; closures returned (`impl Fn`, `Box<dyn Fn>`) |
| `iters.rs` | `map`, `for_each`, `filter`, `fold`, `flat_map`, `zip`, `Option::map` / `and_then` / `unwrap_or_else` / `map_or`, `Result::map` / `map_err`, `sort_by`, `or_insert_with` |
| `nesting.rs` | closures in closures (3 levels), generic helpers, a callback of a callback, `Box<dyn Fn>` chosen by a condition, currying, composition, a recursive function with a callback |
| `fnvalues.rs` | fn items and fn pointers (`fn(String) -> String`), a closure as a pointer, the sink as a pointer, `String::clone` as the callback, tables of boxed functions, a function that returns a pointer |
| `structs.rs` | a closure kept in a struct, an emitter (`Vec<Box<dyn Fn>>`), `&self` methods given to a helper, a trait with a callback parameter and two implementations |
| `errors.rs` | `Result`, `?`, `map_err`, `match`, a closure with `?`, a helper that takes a closure returning `Result`, `or_else`, `and_then` |
| `across.rs` | the helper is in another crate (`shared`); `across_key`: the call of the closure is in that crate, which the extractor gives no candidate (`@miss(silent)`) |
| `globalptr.rs` | a `static` (global) reached through a function that returns its address, and through `OnceLock::get_or_init` (the shape of `targets()` of `parseable.rs`): a store through the returned pointer does not reach the variable (`@miss`); the direct form is found |
| `parseable.rs` | the shapes of the parseable advisories (`bench/parseable`): `web::Query` to the Location header, `web::Json` to the path of `put_object` (a trait with two implementations), `web::Form` stored in a global `OnceLock<RwLock<HashMap>>` and posted to later (**not found**, `pb_target`, `@miss(silent)`: the SSRF of GHSA-64vg that the benchmark misses too), `web::Path` to `Client::get`. The mark of each source is on the line of its `into_inner` (the place where the value of a `param_type` is first used) |
| `fnself.rs` | `Fn` / `FnMut` called through `&self`, two callers each, own signatures so as not to change other counts: the acceptance of the narrowing of the `Fn::call` candidates; the `@fp` its marks still carry are the cases not narrowed yet |
| `narrow.rs` | the candidates of `Fn::call` narrowed to the closures that flow to the receiver and the forms where narrowing would lose a flow, so every candidate stays: a closure that is the result of a call, a closure in a field, a relay; and the edge of the limit (8 callers narrow, 9 do not) |
| `narrow_async.rs` | the same for the receiver held by a coroutine (an `async` block that captures it, an `async fn` that takes it, an `.await` before the clone): narrowed to the closures that flow to it (a closure that no caller passes is quiet), and a form that cannot be followed keeps every candidate; the other caller's closure stays a candidate (`@fp`: the guard does not pass through a coroutine) |
| `main.rs` | a `main`: the program starts somewhere, so what the library has that is `pub` is read as a closed world (`closed_world_entry`). The library with no `main` is `../rust-curated-lib`, and one with a function that another program can call by its symbol is `../rust-curated-ffi` |
| `modelled.rs` | a trait method of the crate that rules.yaml models, called through a generic: the model is applied and the implementation is read as well; `@miss` 0, `@fp` 1. The rows of the standard library that the built-in `internal/model/builtin/rust-std.yaml` carries (`rules.yaml` of this crate has none of them), with no body to read: `write!` on a `String` (`write_fmt`), `Vec::append`, `Vec::extend` and `HashMap::extend` (both read through the row of `Extend::extend`) put what they are given into the receiver |
| `fnlist.rs` | a list of `(name, closure)` pairs: the pair is pushed as it is, as an argument of `add`; the address of the list is given to a function that calls its elements. Both are found (`@miss` 0). The two controls (`pair_other_list`, `addr_other_list`: a closure of the same message type is pushed to another list that is never fired, `@sink(none)`) are reported: `@fp` 2 (`XTALK`), and the source of each reaches the closure of the first list as well (`@noisy(1)` on each). So the two shapes are found because every `Fn` closure of the type is a callee, not because the contents of the list are followed |

**After the narrowing:** what is left of `@fp` and `@noisy` comes from the helpers whose receiver is not followed (a field, a `Box<dyn Fn>`, the result of a call). The counts are the marks of `src/*.rs`, checked by `TestCuratedRust`.

## Closures that capture, and where they are called (`src/callbacks.rs`)

A closure that captures is not a `make_closure` in Rust: it is a struct of its environment (an `alloc`
of the type `{closure@file:line:col}` and a `field_store` for each captured value), and the closure is
a function of that struct, called by `Fn::call` (the candidates are the closures with that parameter
list). So the shape of C-7 (`docs/DESIGN-capture.md`: the captured values are applied where the closure is made) does
not apply to Rust as it is. `callbacks.rs` has four forms that the engine finds now through the
candidates of `Fn::call`: a closure returned by a function, a closure in a closure, a closure that is
made and not called (quiet), a closure that uses its own parameter (quiet). Each has two parameters of
types of its own, as in `fnself.rs`: a closure with the parameters that the others have (a closure with none,
as the one of `thread::spawn`) would be a candidate of their calls, and would change their `@noisy` counts.
A closure that is only given away and called where the engine does not see the call is found now: `thread::spawn` (`spawned`, no `@miss`). So are `Vec::retain` (it has a `calls:` row in `rust-std.yaml`), and a `Box<dyn Fn>` in a field that another function calls, alone or in a `Vec` (the closures that were put in the field are the callees, whichever object holds them; the closures of two objects of one type are not told apart, so each reaches the other's `@sink`). The closure of `spawn` and of `retain` is a candidate of the calls of closures with the same parameters, so other sources reach their sinks (`@noisy`). The writes to a captured variable (`capture.rs`) are found now.

## What is not found yet (`@miss`) and what is reported wrongly (`@fp`, `@noisy`)

The numbers are not written here: `TestCuratedRust` checks every `@miss`, `@fp` and `@noisy` mark of `src/*.rs` against what rivus reports, and the marks are the count. A mark has one of these causes:

* `@miss(silent)` (no uncertainty in the function of the source or of the sink, so no trace): a call or a write that the engine does not see. `ENV-PTR` is a write through a pointer kept in a closure's environment; the forms of `capture.rs`, `iters.rs` and `structs.rs` (a closure that writes or pushes to a captured variable, callbacks kept in a `Vec<Box<dyn Fn>>` and called by `emit`) are found now and carry no `@miss`. What is still marked `@miss(silent)` is a closure whose call is in another crate (`across.rs`: the extractor lists the closures of the crate it reads only, so the call in the other crate has no candidate), a store through the address that a function returns (`slot-fn` of `globalptr.rs`), and the `OnceLock<RwLock<HashMap>>` of `parseable.rs`.
* `@miss` with a kind (not silent): `slot-once` of `globalptr.rs` (`@miss(assumed_call,unmodeled_library_call)`), the store through `OnceLock::get_or_init`, where the function of the source has an uncertainty.
* `@noisy` and most `@fp` come from `XTALK`: the candidates of a closure call are all the closures of its type, so the two callers of one helper (`fire_and_forget` of `pass_closure.rs`) reach each other's sink (`@fp` on a `@nosink`, `@noisy` on a flow that no pair names), and the control of `fnlist.rs` (a closure of the same type pushed to a list that is never fired) is reported. `shared_ctx.rs` fixes two more: the function given to one maker is the callee of every closure it makes (`maker_quiet` reaches the sink of the function that `maker_reaches` gave), and two lists called by one helper (`invoke`) do not tell their closures apart (`list_quiet` reaches the closure of `list_reaches`); each is `@fp` 1 (`@nosink`), and the flows themselves are found. The other `@fp` have their own causes: a closure that returns a constant and still carries its argument (`iters.rs`, `modelled.rs`), an fn item that drops its argument (`fnvalues.rs`), and the guard that does not pass through a coroutine (`narrow_async.rs`).

`fnself.rs`, `narrow.rs` and `narrow_async.rs` are the fixtures of the narrowing of the candidates; `modelled.rs` those of the modelled trait methods.

## Run it

```sh
(cd extractor/rust && cargo build)     # needs a Rust toolchain on the PATH
RIVUS_RUST=$PWD/extractor/rust/target/debug/rivus-rust go test ./cmd/rivus -run TestCuratedRust -v   # about 3 seconds
```

The test runs the extractor on this crate (it runs `cargo check`, which makes `target/`, not committed) and
`rivus analyze -ir`, and compares the findings with the annotations. The crate compiles with plain `cargo check`.

The `@miss(silent)` / `@miss(<kind>)` marks are checked from both sides (a trace that has come to a silent one, or gone from one with a
kind, fails the test). The findings with no step in the function of their source are counted
(`offSourcePath`, BENCH-2): 0 here, a ceiling.
