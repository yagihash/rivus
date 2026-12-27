package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The name of an impl method (`<lib1::Req as lib1::Url>::url2`) holds the paths of its type and trait as rustc prints them, and
// `def_name` leaves it so (the models of std name them so). A worry about the change that made the names the same was
// that `extern crate lib1;` (which makes the app print `app::lib1::...`) would keep the call and the body of such a method apart. For
// a trait method called on the concrete type it does not: the flow is found in both forms, and this pins that. The generic call (`T: Url`) and the `dyn` call of it are the same: 1 in both forms. The cases of a generic type (`impl<T> Url for Req<T>`, a name printed with the type arguments) are the same.
func TestRustImplNamesOfATraitMethodDoNotDependOnExternCrate(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	const lib = `pub struct Req {
    pub u: String,
}

pub trait Url {
    fn url2(&self) -> &str;
}

impl Url for Req {
    fn url2(&self) -> &str {
        &self.u
    }
}
`
	// The same trait implemented for a generic type: rustc prints the name with the type arguments
	// (`<lib1::Req<T> as lib1::Url>::url2`), so the name of the method has `<` and `>` inside the path.
	const genericLib = `pub struct Req<T> {
    pub u: String,
    pub t: T,
}

pub trait Url {
    fn url2(&self) -> &str;
}

impl<T> Url for Req<T> {
    fn url2(&self) -> &str {
        &self.u
    }
}
`
	const handle = "fn handle(req: &%s) { %s }\nfn main() {}\n"
	shapes := []struct{ name, body string }{
		{"concrete", "let _ = std::fs::File::open(req.url2());"},
		{"generic", "fn run<T: Url>(r: &T) { let _ = std::fs::File::open(r.url2()); } run(req);"},
		{"dyn", "fn run(r: &dyn Url) { let _ = std::fs::File::open(r.url2()); } run(req);"},
	}
	type tcase struct {
		name, main, lib, srcType string
		want                     int
		irName                   string // a name the IR has to carry; empty when none is pinned
	}
	var cases []tcase
	for _, sh := range shapes {
		for _, v := range []struct{ name, lib, typ string }{
			{"", lib, "Req"},
			{"generic type, ", genericLib, "Req<u8>"},
		} {
			src := "&lib1::Req" // the param type is printed without the type arguments
			irName := ""
			if v.typ != "Req" {
				irName = "<lib1::Req<T> as lib1::Url>::url2"
			}
			cases = append(cases,
				tcase{v.name + sh.name + ", no extern crate", "use lib1::{Req, Url};\n" + fmt.Sprintf(handle, v.typ, sh.body), v.lib, src, 1, irName},
				tcase{v.name + sh.name + ", extern crate", "extern crate lib1;\nuse lib1::{Req, Url};\n" + fmt.Sprintf(handle, v.typ, sh.body), v.lib, src, 1, irName})
		}
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			write(t, filepath.Join(dir, "Cargo.toml"), "[workspace]\nmembers = [\"lib1\", \"app\"]\nresolver = \"2\"\n")
			write(t, filepath.Join(dir, "lib1", "Cargo.toml"), "[package]\nname = \"lib1\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
			write(t, filepath.Join(dir, "lib1", "src", "lib.rs"), c.lib)
			write(t, filepath.Join(dir, "app", "Cargo.toml"), "[package]\nname = \"app\"\nversion = \"0.1.0\"\nedition = \"2021\"\n\n[dependencies]\nlib1 = { path = \"../lib1\" }\n")
			write(t, filepath.Join(dir, "app", "src", "main.rs"), c.main)
			rules := modelAndRules(t, fmt.Sprintf("model: test/rust-names-impl\nlanguage: rust\nlabels: {used_as: [{name: test/sink.open, means: the file that is opened}]}\n"+
				"entries:\n- type: \"%s\"\n  value_from: [{label: http.request, as: parameter}]\n- function: std::fs::File::open\n  used_as: [{label: test/sink.open, at: arg0}]\n", c.srcType),
				"rules:\n- rule: impl\n  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.open}]}]\n")
			stream, err := exec.Command(bin, dir).Output()
			if err != nil {
				t.Fatalf("the extractor failed: %v", err)
			}
			if c.irName != "" && !strings.Contains(string(stream), c.irName) {
				t.Errorf("the IR has no name %q", c.irName)
			}
			irFile := filepath.Join(dir, "p.jsonl")
			write(t, irFile, string(stream))
			out, err := exec.Command(binary, append([]string{"analyze", "-ir", irFile, "-no-builtin-sources-sinks", "-no-project-rules"}, rules...)...).Output()
			if err != nil {
				if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
					t.Fatalf("analyze: %v", err)
				}
			}
			var rep report.Report
			if err := json.Unmarshal(out, &rep); err != nil {
				t.Fatal(err)
			}
			if len(rep.Findings) != c.want {
				t.Errorf("findings = %d, want %d: %s", len(rep.Findings), c.want, out)
			}
		})
	}
}
