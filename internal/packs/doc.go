// Package packs holds the models of single libraries (web frameworks, database drivers) that rivus ships and loads only when the
// project depends on the library, and decides which of them a run loads.
//
// A pack is a rule file in the format of -rules, with a `pack:` block that names the pack, its language and the libraries
// (dependencies) whose presence loads it, and, for the libraries it has one, a `verified_versions:` record (the range its rows were checked against; a library with no record is one whose range nobody wrote down, and the summary says the version in use is outside the verified ones). The engine's built-in
// rules (internal/model/builtin) are the standard library and the models that carry a value as it is; what is specific to a
// library is a pack, and is loaded by the same mechanism as a model that comes from outside: a shipped pack is not given a place
// of its own in the engine.
//
// Which packs a run loads:
//
//   - automatically, the ones whose dependency is a direct dependency of the project (go.mod without `// indirect`; the
//     dependencies of pubspec.yaml; the dependencies of Cargo.toml, of the workspace's members too), the version coming from the
//     lock file or go.mod. Nothing is fetched: the manifests and the lock files are read, and nothing else;
//   - by name, `-rules builtin:gin` (or `builtin:go/gin`), whether or not the project depends on the library;
//   - never, the ones that `-rules-exclude builtin:gin` names.
//
// A pack is loaded outside the range of its verified_versions too: the result says so (Summary.Packs), it is not silent. What
// could not be read of the dependencies is in the summary as well.
package packs
