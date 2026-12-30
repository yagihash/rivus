package main

import (
	"flag"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// keyedFlag is how one flag of "index" is shown to be in the key of a graph file.
type keyedFlag struct {
	base  []string // what is given in both runs, besides -C
	value string   // not the default
	// part is the entry of the key that has to differ ("": only the hash, when the flag changes which files are read). It
	// is named, so that a flag taken out of the key is seen even when it changes another entry too.
	part string
}

// Every flag of "index" is either in the key, shown here by giving it, or listed with why the key does not change with it. A new flag
// that is in neither fails: left out of the key, an old graph file would be taken as fresh.
func TestEveryIndexFlagIsInTheKeyOrSaysWhyNot(t *testing.T) {
	dir, other, inputs := t.TempDir(), t.TempDir(), t.TempDir()
	write := func(path, content string) string {
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write(filepath.Join(dir, "go.mod"), "module ex\n\ngo 1.22\n")
	write(filepath.Join(dir, "main.go"), "package main\n\nfunc main() {}\n")
	write(filepath.Join(other, "go.mod"), "module ex\n\ngo 1.22\n")
	// another list of files: with no program read, the key has the names of the Go files, not their content
	write(filepath.Join(other, "other.go"), "package main\n\nfunc main() {}\n")
	rules := write(filepath.Join(inputs, "r.yaml"), "rules: []\n")
	irFile := write(filepath.Join(inputs, "ir.jsonl"), "{}\n")
	extractor := write(filepath.Join(inputs, "extractor-a"), "#!/bin/sh\necho a\n")
	extractor2 := write(filepath.Join(inputs, "extractor-b"), "#!/bin/sh\necho b\n")

	keyed := map[string]keyedFlag{
		"C":                        {value: other},
		"allow-deps-under":         {value: inputs, part: "flags.allow-deps-under"},
		"body-replaced":            {value: "example.com/p", part: "flags.body-replaced"},
		"char-taint":               {value: "false", part: "flags.char-taint"},
		"dart-extractor":           {base: []string{"-lang=dart", "-dart-extractor=" + extractor}, value: extractor2, part: "tool.dart.command"},
		"dep-depth":                {value: "3", part: "flags.dep-depth"},
		"dep-dir":                  {value: "vendored", part: "flags.dep-dir"},
		"dep-k":                    {value: "1", part: "flags.dep-k"},
		"ir":                       {value: irFile, part: "flags.ir"},
		"isolation-env":            {value: "A=1", part: "flags.isolation-env"},
		"isolation-read":           {value: inputs, part: "flags.isolation-read"},
		"k":                        {value: "5", part: "flags.k"},
		"lang":                     {value: "dart", part: "flags.lang"},
		"max-implementations":      {value: "7", part: "flags.max-implementations"},
		"no-builtin-rules":         {value: "true", part: "flags.no-builtin-rules"},
		"no-builtin-sources-sinks": {value: "true", part: "flags.no-builtin-sources-sinks"},
		"no-deps":                  {value: "true", part: "flags.no-deps"},
		"no-project-rules":         {value: "true", part: "flags.no-project-rules"},
		"numeric-taint":            {value: "true", part: "flags.numeric-taint"},
		"own-packages-only":        {value: "true", part: "flags.own-packages-only"},
		"read-declared-bodies":     {value: "true", part: "flags.read-declared-bodies"},
		"read-dep":                 {base: []string{"-own-packages-only"}, value: "example.com/p", part: "flags.read-dep"},
		"rules":                    {value: rules, part: "rules.files"},
		"rules-exclude":            {value: "builtin:gin", part: "rules.packs.named"},
		"rust-extractor":           {base: []string{"-lang=rust", "-rust-extractor=" + extractor}, value: extractor2, part: "tool.rust.command"},
		"scc-coarsen":              {value: "7", part: "flags.scc-coarsen"},
		"tests":                    {value: "true", part: "flags.tests"},
		"untrusted":                {value: "true", part: "flags.untrusted"},
	}

	// why the key does not change with a flag: what happens today, not a claim that the file is the same
	const cut = "a run that it cuts can write a graph file with a part of the result, and the key does not tell that file from one of a whole run; the findings in the file say that they are incomplete, the graph commands do not"
	const output = "what is written or printed besides the graph"
	unkeyed := map[string]string{
		"func-timeout": cut,
		"max-passes":   cut,
		"stop-memory":  cut,
		"timeout":      cut,
		"unsafe-host-exec": "the Rust extractor then runs on this machine with the environment of rivus, of which the key has RIVUS_RUST_TARGET only: " +
			"a file made with one environment is not told from a file made with another",
		"flow": "adds the flow layer and what the analysis adds to the graph; the file records its layers, and a command that needs the flow layer refuses a file without it",
		"yes":  "answers the question of -lang auto before it is asked; the languages that are read are in the key",

		"db":            output,
		"ir-out":        output,
		"v":             output,
		"cpuprofile":    output,
		"memprofile":    output,
		"lockprofile":   output,
		"pass-stats":    output,
		"trace-element": output,

		"pass-stats-top":  "shapes the output of -pass-stats",
		"pass-stats-sort": "shapes the output of -pass-stats",

		"workers":              "how many functions are analysed at the same time; the result does not depend on it",
		"max-memory":           "a soft limit of the memory of the Go runtime",
		"isolation-timeout":    "a Rust extraction that goes over it fails",
		"isolation-max-output": "a Rust extraction that goes over it fails",
		"no-fetch":             "whether the dependencies of the Rust project are fetched first; the key has the files that were read, not how they came",
		"allow-fetch-host":     "where the fetch may get from; the key has the files that were read, not where they came from",
		"drop-after-read":      "development: reads the declared packages and drops them afterwards, to compare; the key does not tell the two ways apart",
	}

	newFlags := func() (*flag.FlagSet, *indexCmd) {
		fs := flag.NewFlagSet("index", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		return fs, indexFlags(fs)
	}
	key := func(t *testing.T, args []string) *keyResult {
		t.Helper()
		fs, c := newFlags()
		if err := fs.Parse(args); err != nil {
			t.Fatal(err)
		}
		r, err := (&keyCtx{o: &c.o, dir: c.o.dir}).compute()
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	all, _ := newFlags()
	seen := map[string]bool{}
	all.VisitAll(func(f *flag.Flag) {
		seen[f.Name] = true
		c, inKey := keyed[f.Name]
		why, excused := unkeyed[f.Name]
		switch {
		case inKey && excused:
			t.Errorf("-%s is in both lists", f.Name)
		case excused && why == "":
			t.Errorf("-%s: no reason", f.Name)
		case !inKey && !excused:
			t.Errorf("-%s is new: put it in the key of the graph file and in keyed, or in unkeyed with the reason", f.Name)
		case inKey:
			t.Run(f.Name, func(t *testing.T) {
				base := append([]string{"-C=" + dir}, c.base...)
				before := key(t, base)
				after := key(t, append(base, "-"+f.Name+"="+c.value))
				if before.Hash == after.Hash {
					t.Errorf("-%s=%s: the same hash", f.Name, c.value)
				}
				if c.part != "" && before.Config[c.part] == after.Config[c.part] {
					t.Errorf("-%s=%s: the key has the same %s: %q", f.Name, c.value, c.part, after.Config[c.part])
				}
			})
		}
	})
	for name := range keyed {
		if !seen[name] {
			t.Errorf("keyed has -%s, which index does not have", name)
		}
	}
	for name := range unkeyed {
		if !seen[name] {
			t.Errorf("unkeyed has -%s, which index does not have", name)
		}
	}
}
