# analyze: analyse a project

`rivus analyze [flags] [packages]` looks for the paths (findings) from sources to sinks and prints JSON on standard output. Check the flags with `rivus analyze -h` (for diagnosis and tuning, `-help-all`). Only how to choose is written here.

```sh example
rivus analyze -rules rules.yaml -detail summary ./cases/hello
```

## What to analyse

- `-C <dir>`: the directory to analyse (default `.`). `[packages]` is a Go package pattern (`./...` and so on).
- `-lang auto` (default): the language comes from `go.mod` / `go.work`, `pubspec.yaml` and `Cargo.toml`. Name it with `-lang go,dart`. Reading Rust runs build scripts, so Rust is read only when you answer yes to the question, or pass `-yes` or `-lang rust`. Where there is no sandbox it is not read. A language that was not read is in `summary.unread.skipped_languages`. `rivus setup rust` prepares reading Rust, and `rivus setup dart` prepares the Dart extractor.
- The Rust target: Rust is read with the cfg of `x86_64-unknown-linux-gnu` on every OS (the linux cfg on macOS too; a crate that uses a macOS-only dependency without a cfg may fail the check, and the number of findings may differ from earlier versions). To read code for macOS or Windows, pass the environment variable `RIVUS_RUST_TARGET=<target>` (for example `aarch64-apple-darwin`) and first run `rustup target add <target> --toolchain <toolchain>` (`<toolchain>` is the toolchain that `rivus setup rust` uses). To a sandboxed build, pass it with `-isolation-env RIVUS_RUST_TARGET=<target>`. A value that cannot be used as a triple stops with the reason. The sandbox lets one toolchain be read (the one that `RIVUS_RUST_TOOLCHAIN_DIR` points to; if not set, rustup's default `~/.rustup`; a rivus installed with Homebrew is fixed to the toolchain inside Homebrew), and the rust-std is added to that toolchain (with Homebrew: `RUSTUP_HOME=/opt/homebrew/var/rivus/rustup rustup target add <target> --toolchain <toolchain>`). If the toolchain the extractor is tied to differs from `RIVUS_RUST_TOOLCHAIN_DIR`, the extractor cannot start, and rivus says so and stops before the run. When the build script of a dependency compiles C (cc-rs looks for `x86_64-linux-gnu-gcc` and does not find it), rivus also says it is a problem of the target and not of the code; follow that advice and pass `RIVUS_RUST_TARGET=<your target>` with `-isolation-env`.
- `-tests`: also read what is not in the build, such as tests. By default they are not read (what was not read is in `stats.tests_skipped`).
- `-no-deps`: do not read the source of the dependencies (light, but every call into a dependency is a guess). By default the dependencies are read; of the standard library only the generic instantiations (`slices.Clone`, say) and the methods that are needed (the ones that are called, or those of a type that is a runtime type) are analysed (see `-dep-depth`). Dart: the `package:` dependencies that the code imports are not read. Rust: only the members of the workspace are read, and a call into a dependency is `unmodeled_library_call`. Go: only the packages the pattern names are read; a package of the same module that is outside the pattern has no body read (its types come from the export data). Go: a generic function of a dependency that the pattern does not name has no body either; a call into it gets `unmodeled_library_call` and is a guess. Go: to see the whole module, pass `./...` or drop `-no-deps`.
- `-read-dep package:<name>` (Dart, repeatable): read the body of the named dependency only. A dependency it imports is read only when it is named too. The other dependencies are read as with `-no-deps` (calls into them are guesses) and are listed in `summary.dependencies_not_read`; the project's files and the packages under `-allow-deps-under` are always read, and `-body-replaced` wins over the name. A name that is not in `.dart_tool/package_config.json` stops the run. `-read-deps` reads every dependency, which is what happens without either flag; it cannot be given with `-read-dep`, and neither can be given with `-no-deps`. An index made with these flags is kept apart from one made without.
- `-dep-depth N` (Go): do not read the bodies of dependencies that are N or more import steps away from the project, and leave them to the models (treated as `-body-replaced`: the callee is the model's row, or `unmodeled_library_call` if there is none). A big tree of dependencies is read in seconds, but a path that goes beyond N steps is not followed. The default (0) reads everything. The standard library is not read as packages, so it is not counted here: only the generic functions it instantiates and the methods that are needed (those called, or those of a runtime type; wrappers included), whose bodies go/ssa builds from the source, are in the analysis (even a small program that imports net/http gets many functions with a body, nearly all of them the standard library's; `summary` has the count); every other function of it is the model's row (the built-in std rows). What was left out is in `summary.body_replaced_packages`.
- `-dep-dir <dir>` (Go), `-allow-deps-under <dir>` (Dart): how far is the project and how far is read as a dependency.

## What to print

- `-detail snippet` (default) and `summary`: `summary` leaves out the pieces of code. It is light to see the whole with `summary` first and read the findings you care about with `snippet`.
- `-categories a,b` and `-skip-categories a,b`: narrow by the `category` of a finding. The analysis is the same; the number removed is `summary.categories_excluded`.
- `-sites`: also print the list of the places of sinks and sources (it cannot go with `-detail summary`). For the places alone, `rivus sites` is fast.
- `-db FILE`: from the same read, also write the database (what `rivus index -flow -db` writes; `references/graph.md`).

## Time and memory

- `-timeout 10m`: stop by time. When it stops, it writes the result up to there and ends with exit code 4. `summary.incomplete` and `summary.incomplete_reasons` give the reason, and the result is to be read as **partial** (`references/output.md`).
- `-stop-memory 12GiB`: stop by memory. When the memory in use nears it (95%), it stops like `-timeout`: the result up to there, exit code 4, and `memory` in `summary.incomplete_reasons` (`stats.memory_stopped`; the reason is on stderr too). The result is **partial**. `-max-memory`: a soft limit of memory that stops nothing. `-workers N`: the number of functions analysed at the same time (the result does not change).
- To ask a big project many times, save it once with `rivus index -flow -db FILE` and ask with `query -db FILE` (`references/graph.md`).

## The range of values that are followed

- By default, numbers and bools are not followed (they cannot carry an injection). `-numeric-taint` follows them. The number stopped without following is `summary.numeric_stops`.
- `-char-taint`: also follow the flow that goes through one character read out of a text (a byte, a rune) and back into a text. **It is on by default only when Go alone is read** (`-lang go`, or auto decided Go alone; before that it was off). When Go is mixed with Dart or Rust (`go,dart` by auto, and the like) and with `-ir`, the Go part is also off by default, so pass `-char-taint` to follow it. Turn it off with `-char-taint=false` (then a flow stops at the read of one character, as a `numeric_stop` uncertainty). A flow that uses one character as a number, an index, a length or in a comparison is not followed even when it is on. With `-numeric-taint` it does nothing. Being on can add findings (a handwritten escape or encoding that reads a text a character at a time and builds it again). Such a finding may come only from splitting a text and building it again (more than there really are), and its path carries `char_transform`. Dart and Rust have no effect of the same flag.

## Giving the rules

- Besides the built-in rules, `<dir>/.rivus/rules/*.yaml` is read with no flag (the names read are printed on standard error). `-rules file.yaml` adds one (it can be repeated).
- `-no-builtin-rules`, `-no-project-rules`, `-no-builtin-sources-sinks`: leave them out.
- How to write them: `references/rules.md`.
