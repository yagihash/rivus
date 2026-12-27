package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
)

//go:embed rules.prog.go.yaml.tmpl
var goProgRulesTmpl string

//go:embed rules.prog.dart.yaml
var dartProgRules string

//go:embed rules.prog.dart.rules.yaml
var dartProgRuleFile string

//go:embed rules.prog.rust.yaml.tmpl
var rustProgRulesTmpl string

// progRoot is where the programs of a language are in a checkout of rivus-bench (v0.14.0): <name>/ and truth/<name>.{flow,calls}.jsonl.
func progRoot(bench, lang string) string { return filepath.Join(bench, "programs", lang) }

// progWS is the directory that the Dart and Rust programs are copied into (progLang). A file under it is named by its path in the program
// (progRel): rivus prints an absolute path for these, and the ground truth names req/decode.rs and fakes/db.dart, not decode.rs and db.dart.
var progWS atomic.Value // string

// progRel turns the absolute path of a file of a program copy (<ws>/<name>/<rel>) into <rel>.
func progRel(abs string) (string, bool) {
	ws, _ := progWS.Load().(string)
	if ws == "" {
		return "", false
	}
	rel, err := filepath.Rel(ws, filepath.ToSlash(abs))
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", false
	}
	_, inner, ok := strings.Cut(filepath.ToSlash(rel), "/")
	return inner, ok && inner != ""
}

// progHoldout is the programs of a language that are held out: they are never used to fix rivus, only to read what a fix does. rivus-bench marks them per
// language (`role: holdout` of a program in programs/<lang>/_meta.json), so a program can be held out in one language and not in another.
func progHoldout(bench, lang string) ([]string, error) {
	f := filepath.Join(progRoot(bench, lang), "_meta.json")
	b, err := os.ReadFile(f)
	if err != nil {
		return nil, err
	}
	var meta struct {
		Programs map[string]struct {
			Role string `json:"role"`
		} `json:"programs"`
	}
	if err := json.Unmarshal(b, &meta); err != nil {
		return nil, fmt.Errorf("%s: %w", f, err)
	}
	if len(meta.Programs) == 0 {
		return nil, fmt.Errorf("%s: no programs", f)
	}
	out := []string{}
	for n, p := range meta.Programs {
		if p.Role == "holdout" {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out, nil
}

// progLang gives the Lang that runs rivus on the programs of the language l. ok is false for a language that has no programs in this checkout.
// tmp is a directory that it may write into (the copies of the Dart and Rust programs).
func progLang(l Lang, bench, tmp string) (lang Lang, ok bool, err error) {
	files, err := filepath.Glob(filepath.Join(progRoot(bench, l.Name), "truth", "*.flow.jsonl"))
	if err != nil || len(files) == 0 {
		return Lang{}, false, err
	}
	switch l.Name {
	case "go":
		return goProgLang(), true, nil
	case "dart":
		ws, err := dartProgWorkspace(bench, tmp)
		if err != nil {
			return Lang{}, false, err
		}
		return dartProgLang(ws), true, nil
	case "rust":
		ws, err := rustProgWorkspace(bench, tmp)
		if err != nil {
			return Lang{}, false, err
		}
		return rustProgLang(ws), true, nil
	}
	return Lang{}, false, fmt.Errorf("programs/%s has a ground truth, and benchcmp does not know how to run it yet", l.Name)
}

// progNames gives the programs of a language that have a ground truth, sorted.
func progNames(bench, lang string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(progRoot(bench, lang), "truth", "*.flow.jsonl"))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, f := range files {
		out = append(out, strings.TrimSuffix(filepath.Base(f), ".flow.jsonl"))
	}
	sort.Strings(out)
	return out, nil
}

// goProgLang: a Go program is a package main of the module of rivus-bench with packages below it (req/, svc/, fakes/).
func goProgLang() Lang {
	dir := func(bench, name string) string { return filepath.Join(progRoot(bench, "go"), name) }
	return Lang{
		Name:     "go",
		Title:    "Go",
		RuleFile: benchRuleFile,
		Rules: func(_, name string) (string, error) {
			return render("rules", goProgRulesTmpl, struct{ Package string }{path.Join(modulePath, "programs/go", name)})
		},
		Args:   func(bench, name string) []string { return []string{"-C", dir(bench, name)} },
		Source: func(bench, name string) (*Source, error) { return LoadSourceTree(dir(bench, name)) },
		Decl: func(bench, name string) (func(Pos) Pos, error) {
			src, err := LoadSourceTree(dir(bench, name))
			if err != nil {
				return nil, err
			}
			return src.normalizeDecl, nil
		},
		Check: func(string) error { return nil },
	}
}

// dartProgWorkspace copies the Dart programs into tmp/dart-programs/<name>, next to the pubspec.yaml of fixtures/dart (the path of the runtime made
// absolute; `dart pub get --offline` is run there once), and puts the import of the runtime of the programs in front of the first line of every file:
// the first line of a file of a program is a comment, so no line moves (the take of rivus-bench does the same).
func dartProgWorkspace(bench, tmp string) (string, error) {
	ws := filepath.Join(tmp, "dart-programs")
	pub, err := os.ReadFile(filepath.Join(bench, "fixtures", "dart", "pubspec.yaml"))
	if err != nil {
		return "", err
	}
	rt, err := filepath.Abs(filepath.Join(bench, "harness", "rt", "dart"))
	if err != nil {
		return "", err
	}
	const rel = "path: ../../harness/rt/dart"
	if !strings.Contains(string(pub), rel) {
		return "", fmt.Errorf("fixtures/dart/pubspec.yaml has no %q: the workspace of the Dart programs cannot be made", rel)
	}
	pub = []byte(strings.Replace(string(pub), rel, "path: "+rt, 1))
	if err := copyProgram(progRoot(bench, "dart"), ws, ".dart", "import 'package:rivus_bench_rt/prog.dart'; "); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(ws, "pubspec.yaml"), pub, 0o644); err != nil {
		return "", err
	}
	dart := dartCommand()
	cmd := exec.Command(dart[0], append(append([]string{}, dart[1:]...), "pub", "get", "--offline")...)
	cmd.Dir = ws
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("%s: `dart pub get --offline` in %s failed: %w: %s", dartNotRun, ws, err, strings.TrimSpace(string(out)))
	}
	progWS.Store(ws)
	return ws, nil
}

func dartProgLang(ws string) Lang {
	return Lang{
		Name:     "dart",
		Title:    "Dart",
		Rules:    func(_, _ string) (string, error) { return dartProgRules, nil },
		RuleFile: dartProgRuleFile,
		Args: func(bench, name string) []string {
			args := []string{"-lang", "dart", "-allow-deps-under", filepath.Join(bench, "harness"), "-C", filepath.Join(ws, name)}
			if dartExtractor != "" {
				args = append(args, "-dart-extractor", dartExtractor)
			}
			return args
		},
		Decl: func(_, name string) (func(Pos) Pos, error) { return dartProgDeclPlace(filepath.Join(ws, name)), nil },
		ExpectCol: func(bench, name string) (func(Pos) int, error) {
			return dartCallCol(filepath.Join(progRoot(bench, "dart"), name)), nil
		},
		Check: func(bench string) error { return checkDart(bench, dartExtractor) },
	}
}

// rustProgImports is put in front of the first line of every file of a Rust program (no line moves; the first line is a comment).
const rustProgImports = "#[allow(unused_imports)] use crate::rt::{d, p, t}; #[allow(unused_imports)] use crate::progrt::{sink_at, sink_string_at, source_at, source_string_at}; "

// rustProgWorkspace makes a crate of each Rust program at tmp/rust-programs/fixtures/rust/<name> (the layout of the combos, so that the runtime of the
// harness is at ../../../harness/rt/rust): driver.rs is the crate root, which includes the runtime (rt, progrt), the main file of the program (main.rs, the
// module prog) and every other file as a module named by its path with "/" written "_" (fakes/db.rs is crate::fakes_db), as rivus-bench's take builds
// them. The root is not main.rs so that the files keep the names of the ground truth.
func rustProgWorkspace(bench, tmp string) (string, error) {
	ws := filepath.Join(tmp, "rust-programs")
	if err := copyTree(filepath.Join(bench, "harness", "rt", "rust"), filepath.Join(ws, "harness", "rt", "rust")); err != nil {
		return "", fmt.Errorf("%s: the runtime crate of the harness: %w", rustNotRun, err)
	}
	crates := filepath.Join(ws, "fixtures", "rust")
	if err := copyProgram(progRoot(bench, "rust"), crates, ".rs", rustProgImports); err != nil {
		return "", err
	}
	names, err := progNames(bench, "rust")
	if err != nil {
		return "", err
	}
	for _, n := range names {
		dir := filepath.Join(crates, n)
		var mods []string
		err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".rs") {
				return err
			}
			rel, err := filepath.Rel(dir, p)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if rel == "main.rs" {
				return nil
			}
			mods = append(mods, fmt.Sprintf("#[path = %q]\n#[allow(dead_code, unused_imports, unused_variables)]\npub mod %s;", rel, strings.ReplaceAll(strings.TrimSuffix(rel, ".rs"), "/", "_")))
			return nil
		})
		if err != nil {
			return "", err
		}
		sort.Strings(mods)
		driver := "#[path = \"../../../harness/rt/rust/src/rt.rs\"]\n#[allow(dead_code)]\nmod rt;\n" +
			"#[path = \"../../../harness/rt/rust/prog/progrt.rs\"]\n#[allow(dead_code)]\nmod progrt;\n" +
			"#[path = \"main.rs\"]\n#[allow(dead_code, unused_imports, unused_variables)]\nmod prog;\n" +
			strings.Join(mods, "\n") + "\nfn main() {}\n"
		cargo := fmt.Sprintf("[package]\nname = %q\nversion = \"0.0.0\"\nedition = \"2024\"\npublish = false\n\n[[bin]]\nname = %q\npath = \"driver.rs\"\n", n, n)
		for f, b := range map[string]string{"driver.rs": driver, "Cargo.toml": cargo} {
			if err := os.WriteFile(filepath.Join(dir, f), []byte(b), 0o644); err != nil {
				return "", err
			}
		}
		if err := rustLockfile(dir); err != nil {
			return "", err
		}
	}
	progWS.Store(crates)
	return ws, nil
}

func rustProgLang(ws string) Lang {
	dir := func(name string) string { return filepath.Join(ws, "fixtures", "rust", name) }
	return Lang{
		Name:     "rust",
		Title:    "Rust",
		RuleFile: benchRuleFile,
		Rules: func(_, name string) (string, error) {
			return render("rules", rustProgRulesTmpl, struct{ Crate string }{rustCrate(name)})
		},
		Args: func(_, name string) []string {
			args := []string{"-lang", "rust", "-C", dir(name)}
			if rustExtractor != "" {
				args = append(args, "-rust-extractor", rustExtractor)
			}
			return args
		},
		Check: func(bench string) error { return checkRust(bench, rustExtractor) },
		// rivus reports a place of a Rust program at the column of the truth (the start of the call or of the macro), so the column is compared as it is
		ExpectCol: func(string, string) (func(Pos) int, error) { return func(p Pos) int { return p.Col }, nil },
	}
}

// copyProgram copies the programs of src (<name>/...) into dst, the files that end in ext with prefix put in front of their first line. The directories of
// the ground truth (truth/) are left out. A Dart part (a file whose first directive is `part of`) gets no prefix: a part cannot hold a directive other than
// `part of`, so an import put in front of it would break the input.
func copyProgram(src, dst, ext, prefix string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return os.MkdirAll(dst, 0o755)
		}
		if first, _, _ := strings.Cut(filepath.ToSlash(rel), "/"); first == "truth" {
			return filepath.SkipDir
		}
		to := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(to, 0o755)
		}
		if !d.Type().IsRegular() || !strings.HasSuffix(p, ext) {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		// the generator leaves the line of the entry probe ({{probe}}) of a shared fake as it is, and the take of rivus-bench writes the probe on it: here
		// it is a blank line (no line moves), as in a function of the program
		b = bytes.ReplaceAll(b, []byte("{{probe}}"), nil)
		pre := prefix
		if ext == ".dart" && dartIsPart(b) {
			// a part has no directive but its `part of`: the import of the runtime is the library's, and the part reads the names through it
			pre = ""
		}
		return os.WriteFile(to, append([]byte(pre), b...), 0o644)
	})
}

// dartProgDeclPlace is dartDeclPlace for a program: a function of a program has a doc comment ("///") before it, and rivus declares it at the first line of
// the comment (as it does at the first annotation), where the ground truth has the line of the name. The place is moved to the first following line that is
// not an annotation or a comment (the places are compared by line).
func dartProgDeclPlace(dir string) func(Pos) Pos {
	return dartDeclMover(dir, func(t string) bool { return strings.HasPrefix(t, "@") || strings.HasPrefix(t, "//") })
}
