package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The batches of the Go combos load the fixtures of the directions that are measured and no others, and every job is below one of the loaded
// patterns: a job outside them would load its packages by itself.
func TestCombosBatchLoadsTheMeasuredDirections(t *testing.T) {
	roots := map[string]string{
		dirArg: "combos/go/fixtures", dirRet: "combos/go/return/fixtures", dirAsync: "combos/go/async/fixtures",
		dirDyn: "combos/go/dyn/fixtures", dirNest: "combos/go/nest/fixtures", dirTry: "combos/go/try/fixtures",
	}
	bench := t.TempDir()
	files := map[string]string{}
	for _, root := range roots {
		truth := filepath.Dir(root) + "/truth/a"
		files[truth+".flow.jsonl"] = `{"fixture":"a","id":"i","func":"flow_a__pkg","flow":true,"type":"int","source":"fixture.go:9:7","sink":"fixture.go:10:2","ctx":"pkg","combo":"go-a@pkg","dir":"arg"}` + "\n"
		files[truth+".calls.jsonl"] = ""
		files[root+"/a/fixture.go"] = fixtureSrc
	}
	writeFiles(t, bench, files)

	specs := filepath.Join(t.TempDir(), "specs")
	// each batch file is kept, one to a line, and every job is answered
	fake := filepath.Join(t.TempDir(), "rivus")
	script := "#!/bin/sh\n[ \"$1 $2\" = 'analyze -batch' ] || { echo \"not a batch: $*\" >&2; exit 3; }\n" +
		"cat \"$3\" >> " + specs + "; echo >> " + specs + "\n" +
		"n=0; printf '['\n" +
		"for o in $(grep -o '\"output\":\"[^\"]*\"' \"$3\" | sed 's/\"output\":\"//; s/\"$//'); do\n" +
		"  echo '{\"findings\":[],\"uncertainties\":[]}' > \"$o\"\n" +
		"  [ $n -gt 0 ] && printf ','; n=$((n+1)); printf '{\"output\":\"%s\",\"exit\":0}' \"$o\"\n" +
		"done\nprintf ']'\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	check := func(dirs ...string) {
		t.Run(fmt.Sprint(dirs), func(t *testing.T) {
			_ = os.Remove(specs)
			if _, err := runCombos("go", fake, bench, 1, false, dirs...); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(specs)
			if err != nil {
				t.Fatal(err)
			}
			var spec batchSpec
			if err := json.Unmarshal(data, &spec); err != nil {
				t.Fatalf("not one batch: %v", err)
			}
			var want []string
			for _, d := range dirs {
				want = append(want, "./"+roots[d]+"/...")
			}
			if !slices.Equal(spec.Patterns, want) {
				t.Errorf("patterns %v, want %v", spec.Patterns, want)
			}
			if len(spec.Jobs) != len(dirs) {
				t.Fatalf("%d jobs, want %d", len(spec.Jobs), len(dirs))
			}
			for _, j := range spec.Jobs {
				c := j.Args[slices.Index(j.Args, "-C")+1]
				if !slices.ContainsFunc(spec.Patterns, func(p string) bool {
					return strings.HasPrefix(c, filepath.Join(spec.Root, strings.TrimSuffix(p, "/..."))+string(filepath.Separator))
				}) {
					t.Errorf("%s is under none of %v", c, spec.Patterns)
				}
			}
		})
	}
	for d := range roots {
		check(d)
	}
	check(dirArg, dirRet, dirAsync, dirDyn, dirNest, dirTry)
}
