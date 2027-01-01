# flags: what `-h` leaves out

`rivus <command> -h` (and `-help-all`) gives each flag a line or two. This file has the details of the flags of the commands that read code, for the ones that need more. How to choose among them is in `references/analyze.md`, rule packs in `references/rules.md`, the output fields in `references/output.md` and `references/stats.md`; what is said there is not repeated here.

## What is read

- `-lang`: a list is separated by commas. `-lang rust` asks nothing. The languages decided make a different index.
- `-yes`: says yes to the question that `-lang auto` asks about a Rust project; needed where there is no terminal to ask.
- `-untrusted`: the go commands get `CGO_ENABLED=0`, `GOTOOLCHAIN=local`, `GOFLAGS=-mod=readonly` (`-mod=vendor` when `go.mod` says go 1.14 or later and `vendor/modules.txt` is there; `vendor/` that does not fit `go.mod` is an error of the go command), `GOWORK=off`, `GOVCS=*:off`, `GOPACKAGESDRIVER=off` and your `GOPROXY` without `direct`; the project's rules are not loaded. One command has cgo on, `go list -find` of the patterns, which compiles nothing: it finds the directories whose files all use cgo, so that they are told as unread. How Dart and Rust are read does not change.
- `-tests`: Go: `_test.go` files. Dart: `test/` and the dependencies declared for development only. Rust: tests, examples, benches and `[dev-dependencies]`.
- `-no-deps`: takes about a sixth of the memory.
- `-read-dep`: the name that no dependency has is judged per language (Go: no package which is imported has it; Dart: the `package_config.json` of the project does not; Rust: `cargo metadata` does not).
- `-allow-deps-under`: Dart reads these packages as dependencies. The `package_config.json` of the project says where its dependencies are and is not trusted: only the project, the pub cache and the SDKs are read without being asked (a monorepo's sibling packages need this flag). Go and Rust read the packages under it only with `-own-packages-only`.
- `-dep-dir`: without it, the packages of the main module, of `go.work` and of a module that a `replace` points to by a directory are the project (the flag is for a third-party copy put in place by a `replace`). The directories are in `summary.dep_dirs`.
- `-body-replaced`: names the package given and no other; `PATH/...` is it and what is under it. It is for a try: a model file declares the same with `library`, `bodies.default: replaced_by_rows` and `bodies.packages`, with the reason in `bodies.reason`. A model file of yours also leaves out the code of the project in these packages; the flag leaves out only dependencies and packages outside the patterns given.

## Rules

- `-no-builtin-sources-sinks`: without the built-in sinks, `-categories` knows only the categories of your sinks. Which of your sources a built-in check hides is said by its `only_on_values_from` and by the rules that name it (`references/rules.md`). With `-no-builtin-rules` too, `-no-builtin-rules` wins.
- `-read-declared-bodies`: also reads the bodies that the `bodies` of model files declare `replaced_by_rows`. `summary.body_replaced_ignored` says how many declarations were left out.
- `-drop-after-read` (development): reads the packages that are declared as if they were not, and leaves their functions out of the program afterwards. The result is the same as when the extractor does not read them; it takes more time and memory.

## The Rust build

- `-unsafe-host-exec`: the build scripts and proc macros of the project run on this machine, with your rights. By default the extractor runs under the sandbox of the system (Seatbelt on macOS, Landlock and seccomp on Linux); on another system nothing is run without this flag. `RIVUS_UNSAFE_HOST_EXEC=1` is the same.
- `-isolation-env NAME=VALUE`: the value is written on the command line. It is given to the stage that extracts, not to the one that fetches, and nothing is taken from your environment (use it for a build script that needs a setting it would fetch otherwise, such as `LOCAL_ASSETS_PATH`).
- `-allow-fetch-host HOST`: the hosts are the ones that `Cargo.lock` names (git dependencies on any host, other registries). The repository can send the fetch on to other places (its submodules, redirects); that is not prevented until the network of the fetch stage is narrowed.

## Depth of the analysis

- `-k`: unless `-k` is given, the paths are cut at 5 in a function of a Go project, except in a function that is, or calls into (directly or not), a cycle of two functions or more of the call graph (3 there; a function that only calls itself is not one); in a Dart function of the project, the paths without closure-captured steps are cut at 4 and the pointer steps are not counted. The functions of the dependencies are cut at `-dep-k`. A `depth_limit` record (`path_limit:`) and the note `access_path_truncated` say the depth that was used. `-k 3` is the depth before the deeper default.
- `-dep-k`: the default is 2, but not deeper than `-k` when `-dep-k` is not given; 0 is the same as `-k`, and `-dep-k 3` is the depth before the default was 2. A smaller depth makes the analysis of heavy dependencies cheaper and adds flows (a path that is cut stands for everything below it: `access_path_truncated`).
- `-scc-coarsen`: the group is a strongly connected component of the call graph, of functions of the dependencies; it is solved with access paths cut at depth 0 from the start. It keeps a very large group from not finishing, and adds flows in it (`scc_coarsened`, `depth_limit`). Only the call graph decides it, so it is the same on any machine.

## Time and memory

- `-max-memory`: the sizes are written as `6GiB`, `6GB`, `512MiB` or bytes; `off` is no limit, the default one too. Without it, `GOMEMLIMIT` is used when set, else a quarter of the memory of the machine (of the cgroup if smaller), at least min(4GiB, half of it). It is soft: below what the analysis holds live it is not kept, and the collector runs all the time. The result does not depend on it (`summary.memory_limit_*`).
- `-stop-memory`: the sizes are written as for `-max-memory`; `off`, the default, is no limit. The memory is checked every 250 ms and at the end of each phase, and in the analysis before each function and inside it (a function stopped there is in `summary.functions_cut` as `memory_stop`), so the run may go on a little after the limit: give a size below the memory of the machine. It is also checked before each finding is built and written. Before the analysis, a step that is still going on is given 2 s and then left (in `-batch` it is finished). When `-max-memory` and `GOMEMLIMIT` are not given, the soft limit is set to 80% of it.
