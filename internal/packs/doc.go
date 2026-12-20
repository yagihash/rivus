// Package packs holds the models of single libraries (web frameworks, database drivers) that rivus ships and loads only when the
// program uses the library, and decides which of them a run loads.
//
// A pack is a rule file in the format of -rules, with a `pack:` block that names the pack, its language and the libraries
// (dependencies) whose use loads it, and, for the libraries it has one, a `verified_versions:` record (the range its rows were checked against; a library with no record is one whose range nobody wrote down, and the summary says the version in use is outside the verified ones). The engine's built-in
// rules (internal/model/builtin) are the standard library and the models that carry a value as it is; what is specific to a
// library is a pack, and is loaded by the same mechanism as a model that comes from outside: a shipped pack is not given a place
// of its own in the engine.
//
// Which packs a run loads, decided after the code is read:
//
//   - automatically, the ones whose library the program uses (UsedUnits): a function of it that was read is in the program,
//     or a function that was read calls into it or has a type of it. The code of the project counts, and so does the code of a
//     dependency that was read, so a library that only a framework calls (a template engine, a SQL driver) is found through the
//     framework's body. A library that nothing of the program reaches is not loaded: its rows would match nothing. The version
//     comes from the build (Go: the build list, go.work and indirect requirements included), pubspec.lock or Cargo.lock; where
//     none says it the version is not known, and the result says so. The manifests (go.mod, pubspec.yaml, Cargo.toml) are not read;
//   - by name, `-rules builtin:gin` (or `builtin:go/gin`), whether or not the program uses the library;
//   - never, the ones that `-rules-exclude builtin:gin` names.
//
// What the program has depends on how it was read: with -no-deps, -dep-depth or a package declared as replaced by its models, the
// bodies of the dependencies are not read, and a library that only they call is not seen. Nothing is fetched.
//
// A pack whose library the project names (go.mod's requirements and the modules of the import graph, pubspec.yaml, Cargo.toml) and
// that was not loaded is in Summary.NotLoaded with why: nothing of what was read uses it, it may be used by a body that was not read, or
// -rules-exclude. Packs of libraries that the project does not name are not listed.
//
// A pack is loaded outside the range of its verified_versions too: the result says so (Summary.Packs), it is not silent. What
// could not be read of the dependencies is in the summary as well.
package packs
