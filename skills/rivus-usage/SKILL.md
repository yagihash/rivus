---
name: rivus-usage
description: How to use rivus, a taint analysis tool for Go / Dart / Rust. Use it to find the paths along which a value from outside reaches a dangerous operation, to read findings and uncertainties, to write your own source and sink rules, or to look up the call graph (who calls whom).
---

# How to use rivus

rivus builds, for Go / Dart / Rust code, **the paths along which a value from outside (a source) reaches a dangerous operation (a sink)**, across functions, files and packages. It is a taint analysis tool. The result is JSON on standard output.

- What it does: reports paths (findings). Tells which sources reach a given sink, or which sinks a given source reaches. Looks up the call graph (who calls whom; not the flow of values).
- It does not judge whether code is safe. No finding is not a proof of safety. What it could not solve is said as an **uncertainty** (`uncertainties` in the output of `rivus analyze`, and `uncertainties` of each finding). Never answer "no problem" without reading the uncertainties.
- Rust is not read by default, because reading a Rust project runs the project's build scripts and proc macros. It is read only when you answer yes to the question on the terminal, or pass `-yes` or `-lang rust`. A language that was not read is listed in `summary.unread.skipped_languages` with the reason. In a directory that holds only a Rust project, answering no ends with exit code 3.
- Go: a module under the directory with its own `go.mod` is not part of `./...`. rivus names it on stderr and in `summary.unread.modules_not_included` and does not analyse it: use it in a `go.work`, or run rivus in it, before saying anything about the whole repository.
- Without `-lang`, the language comes from the directory's `go.mod` / `go.work`, `pubspec.yaml` and `Cargo.toml`.

## Before the work

Before you start, always run this against this `SKILL.md` (it checks that the skill and rivus versions go together). The path is where this `SKILL.md` is.

```sh example exit=11
rivus skill check ../../skills/rivus-usage/SKILL.md
```

The example above runs against the `SKILL.md` in the rivus repository, which has no `metadata.github-ref`, so it answers 11. For a skill installed with `gh skill install` it answers `0` or `10`.

| Exit code | Meaning | What to do |
|---|---|---|
| 0 | the skill and rivus have the same major and minor version | go on |
| 11 | cannot tell (the skill was not installed from a Release, or rivus is not a Release build) | tell the user, and go on |
| 10, 1, anything else | the versions differ, `SKILL.md` cannot be read, and so on | do not work; tell the user the one line of the output |

## Commands

Check the flags with `rivus <command> -h` (the flags for diagnosis and tuning: `-help-all`). They are not listed here.

| Command | What it does |
|---|---|
| `sites` | list the places where source and sink rules match (fast; no analysis) |
| `analyze` | find the paths (findings) from sources to sinks across functions (`-db FILE` also writes the database) |
| `query` | fix one sink or one source and look up what reaches it (`-sink`, `-source`, `-site`; `-db FILE` answers from a saved database) |
| `index` | read the code once and save its call graph to a database (`-db FILE` is where to write; `-flow` also runs the analysis and saves its findings) |
| `graph` | search the call graph that `index` saved (`-db FILE`): calls (`callers`, `callees`, `path` and so on), not the flow of values |
| `resolve` | find where the places seen earlier (bookmarks) are in the current code (`-db FILE` answers from a saved database) |
| `diff` | compare two results of `analyze` (before and after a model): the findings gone and new, by sink, and the work (`references/models.md`) |
| `models` | look at the models of functions (`models coverage`, `models heavy`, `models versions`) |
| `setup` | prepare what reading a language needs (`setup rust`, `setup dart`) |
| `cache` | list and remove the places of the Rust dependencies that rivus fetched |

For code you do not trust, pass `-untrusted`: Go is then read without cgo, toolchain downloads, your `GOFLAGS` or the project's rules (`vendor/`, if there is one, is read) (Dart and Rust are read as without it).

Write the flags before the patterns (packages). A flag such as `-rules` after the pattern is read as a package, which is a usage error (exit 2).

Examples (against rivus's own test code; in your own project, drop `-rules` and use `./...` or `-C <dir>`):

```sh example
rivus sites -rules rules.yaml -rules rules.rules.yaml ./cases/hello
rivus analyze -rules rules.yaml -rules rules.rules.yaml -detail summary ./cases/hello
rivus query -rules rules.yaml -rules rules.rules.yaml -sink example.com/cases/lib.Sink ./cases/hello
```

```sh example
rivus index ./cases/hello
rivus graph callers -C . lib.Sink
```

## What to read for what

| Situation | Read |
|---|---|
| analyse a project, choose flags, limit time and memory | `references/analyze.md` |
| what a flag does beyond its line in `-h` | `references/flags.md` |
| read the output: findings, paths, uncertainties, `summary` | `references/output.md` |
| look up calls (`index`, `graph`, `resolve`) and keep a database | `references/graph.md` |
| follow a place found with grep to its callers, sources and sinks | `references/grep-graph.md` |
| your own sources and sinks; add rules; give them from outside | `references/rules.md` |
| a library that wraps another one, or a framework with no model, gives no finding | [`references/rules.md`, "Models and dependencies"](references/rules.md#models-and-dependencies) |
| your row and a bundled one meet, or `extend` or `cancel` does not do what you expected | [`references/precedence.md`](references/precedence.md) |
| a file of the old format is refused: move it to a model file and a rule file | `references/migrate.md` |
| look into functions that have no model (`models coverage` and so on), and see what a model changed (`diff`) | `references/models.md` |
| read the `stats` fields of the output | `references/stats.md` |

## Exit codes

| Code | Meaning |
|---|---|
| 0 | success. It is 0 even with findings (a finding is not an error) |
| 1 | error |
| 2 | usage error (a flag or an argument) |
| 3 | in a directory that holds only a Rust project, the question whether to read it was answered no (nothing was read) |
| 4 | the analysis did not finish (`-timeout` or a limit stopped a function of the project or a `-func-timeout` stopped a function of a dependency; a function of a dependency that the work limit stopped is left out and analysed again, and is not a reason), or a package could not be read (a type error and the like, or a cgo file under `-untrusted`; `unread_package:<package>:<kind>` in `incomplete_reasons`). The result is written, and `summary.incomplete` and `summary.incomplete_reasons` say why. Read it as a partial result. One case writes no result: a run with `-timeout` or `-stop-memory` that did not stop at its limit is ended by force, and standard error says `stopped by the last guard` and the stage |
| 5 | `query -db` or `resolve -db` was put to a database that has no flow layer (one made with `rivus index -db` alone). It cannot answer, which is not "no finding". Write it again with `rivus index -flow -db`, as standard error says |
| 6 | `graph`, `query -db`, `resolve -db` or `models coverage -db` was put to a database made from an input other than the current one (an old database). It does not answer. See the list of differences on standard error and write it again with `rivus index -db` (the same with `-flow`). If an old answer will do, add `-stale`: it answers with `stale: true` and `stale_reasons` |
| 10 | the skill and rivus versions do not go together (`skill check`) |
| 11 | cannot tell (`skill check`) |
| 130 | interrupted |
