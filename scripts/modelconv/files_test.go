package main

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
)

// outermost drops the declarations that a tree of the same list, with the same reason and own_code, covers. Where one
// module of a library is under another, a model file declares it a second time on its own, which covers nothing more.
func outermost(in []model.BodyReplaced) []model.BodyReplaced {
	var out []model.BodyReplaced
	for _, b := range in {
		if !slices.ContainsFunc(in, func(o model.BodyReplaced) bool {
			return o.Package != b.Package && o.Tree() && o.Covers(b.Root()) && o.OwnCode == b.OwnCode && o.Reason == b.Reason
		}) {
			out = append(out, b)
		}
	}
	return out
}

// The libraries and the replaced packages of a file, in the shapes that they take, each with the other parts of a file
// that are converted: what is read back means the same, and what a model file cannot say is counted.
func TestFileParts(t *testing.T) {
	replaced := func(reason string, packages ...string) []model.BodyReplaced {
		var out []model.BodyReplaced
		for _, p := range packages {
			out = append(out, model.BodyReplaced{Package: p, Reason: reason})
		}
		return out
	}
	own := replaced("r", "a.dev/x/...")
	own[0].OwnCode = true
	for _, tc := range []struct {
		name     string
		lang     string
		modules  []string
		replaced []model.BodyReplaced
		types    []model.BodyReplacedType
		library  string // the key of `library`
		packages []string
		reads    []string // what of the declarations is read back, the covered ones apart
		left     counts
		noRead   bool // verified_versions does not say which version was read
	}{
		{name: "one module, all of it", modules: []string{"a.dev/x"}, replaced: replaced("r", "a.dev/x/..."),
			library: "module", reads: []string{"a.dev/x/..."}},
		{name: "one module, a part", modules: []string{"a.dev/x"}, replaced: replaced("r", "a.dev/x", "a.dev/x/in/..."),
			library: "module", packages: []string{"a.dev/x", "a.dev/x/in/..."}, reads: []string{"a.dev/x", "a.dev/x/in/..."}},
		{name: "two modules, all of them", modules: []string{"a.dev/x", "a.dev/y"}, replaced: replaced("r", "a.dev/y/...", "a.dev/x/..."),
			library: "modules", reads: []string{"a.dev/x/...", "a.dev/y/..."}},
		{name: "two modules, all of one and a part of one", modules: []string{"a.dev/x.v9", "a.dev/y"}, replaced: replaced("r", "a.dev/x.v9/...", "a.dev/y"),
			library: "modules", packages: []string{"a.dev/x.v9/...", "a.dev/y"}, reads: []string{"a.dev/x.v9/...", "a.dev/y"}},
		{name: "two modules, nothing of one", modules: []string{"a.dev/x", "a.dev/y"}, replaced: replaced("r", "a.dev/x/..."),
			library: "modules", packages: []string{"a.dev/x/..."}, reads: []string{"a.dev/x/..."}},
		{name: "a module under another", modules: []string{"a.dev/x", "a.dev/x/sub"}, replaced: replaced("r", "a.dev/x/..."),
			library: "modules", packages: []string{"a.dev/x/..."}, reads: []string{"a.dev/x/..."}},
		{name: "a crate", lang: "rust", modules: []string{"a-b", "c"}, replaced: replaced("r", "a_b"),
			library: "modules", packages: []string{"a_b"}, reads: []string{"a_b"}},
		{name: "own code beside one that can be said", modules: []string{"a.dev/x", "a.dev/y"}, replaced: append(slices.Clone(own), replaced("r", "a.dev/y/...")...),
			library: "modules", packages: []string{"a.dev/y/..."}, reads: []string{"a.dev/y/..."}, left: counts{"body_replaced_packages": 1}},
		{name: "own code alone", modules: []string{"a.dev/x"}, replaced: own,
			library: "module", left: counts{"body_replaced_packages": 1}},
		{name: "outside the library", modules: []string{"a.dev/x"}, replaced: replaced("r", "a.dev/z/...", "a.dev/x/..."),
			library: "module", reads: []string{"a.dev/x/..."}, left: counts{"body_replaced_packages": 1}},
		{name: "no library", replaced: replaced("r", "a.dev/x/..."), left: counts{"body_replaced_packages": 1}},
		{name: "a package of Dart", lang: "dart", modules: []string{"x"}, replaced: replaced("r", "package:x"),
			library: "module", reads: []string{"package:x"}},
		{name: "a package of Dart and what is under it", lang: "dart", modules: []string{"x"}, replaced: replaced("r", "package:x/..."),
			library: "module", packages: []string{"package:x/..."}, reads: []string{"package:x/..."}},
		{name: "two packages of Dart, one of them", lang: "dart", modules: []string{"x", "y"}, replaced: replaced("r", "package:y"),
			library: "modules", packages: []string{"package:y"}, reads: []string{"package:y"}},
		{name: "a package of Dart outside the library", lang: "dart", modules: []string{"x"}, replaced: replaced("r", "package:x_y"),
			library: "module", left: counts{"body_replaced_packages": 1}},
		{name: "two reasons", modules: []string{"a.dev/x", "a.dev/y"}, replaced: append(replaced("r", "a.dev/x/..."), replaced("s", "a.dev/y/...")...),
			library: "modules", left: counts{"body_replaced_packages": 2}},
		{name: "a type beside a package", modules: []string{"a.dev/x", "a.dev/y"}, replaced: replaced("r", "a.dev/x/..."),
			types:   []model.BodyReplacedType{{Type: "a.dev/y.T", Reason: "r"}},
			library: "modules", packages: []string{"a.dev/x/..."}, reads: []string{"a.dev/x/..."}, left: counts{"body_replaced_types": 1}},
		{name: "no version that was read", modules: []string{"a.dev/x"}, noRead: true,
			library: "module", left: counts{"verified_versions without checked_with": 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lang := tc.lang
			if lang == "" {
				lang = "go"
			}
			rs := &model.RuleSet{Name: "rivus/" + lang + "/made@1", Origin: "builtin:" + lang + "-made.yaml",
				BodyReplaced: tc.replaced, BodyReplacedTypes: tc.types,
				VerifiedVersions: []model.VerifiedVersion{{Package: "a.dev/x", Versions: ">=1.0.0 <2.0.0", CheckedWith: "v1.0.0", Checked: "2000-01-02"}},
				Rejected:         []model.Rejected{{Symbol: "a.dev/x.No"}},
				Propagators:      []model.Propagator{{Symbol: "a.dev/x.Copy", Flows: []model.Flow{{From: "arg0", To: "result"}}}},
			}
			if tc.noRead {
				rs.VerifiedVersions[0].CheckedWith = ""
			}
			if tc.modules != nil {
				rs.Pack = &model.Pack{Name: "made", Lang: lang, Dependencies: tc.modules}
			}
			all, read := convertAndRead(t, []*model.RuleSet{rs})
			c := all[0]
			if got, want := len(read[0].VerifiedVersions), len(c.done.VerifiedVersions); got != want || (want == 0) != tc.noRead {
				t.Errorf("verified_versions: %d read, %d converted", got, want)
			}
			if tc.left == nil {
				tc.left = counts{}
			}
			if !reflect.DeepEqual(c.left, tc.left) {
				t.Errorf("not converted: got %v, want %v", c.left, tc.left)
			}
			var doc struct {
				Library map[string]any `yaml:"library"`
				Bodies  struct {
					Packages []string `yaml:"packages"`
				} `yaml:"bodies"`
			}
			if err := yaml.Unmarshal(c.data, &doc); err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(slices.Sorted(maps.Keys(doc.Library)), " "); got != tc.library {
				t.Errorf("key of library: got %q, want %q", got, tc.library)
			}
			if !slices.Equal(doc.Bodies.Packages, tc.packages) {
				t.Errorf("packages: got %v, want %v", doc.Bodies.Packages, tc.packages)
			}
			if !reflect.DeepEqual(read[0].Pack, rs.Pack) {
				t.Errorf("library: got %+v, want %+v", read[0].Pack, rs.Pack)
			}
			var reads []string
			for _, b := range outermost(read[0].BodyReplaced) {
				if b.OwnCode || b.Reason != "r" {
					t.Errorf("read %+v", b)
				}
				reads = append(reads, b.Package)
			}
			if slices.Sort(reads); !slices.Equal(reads, tc.reads) {
				t.Errorf("read: got %v, want %v", reads, tc.reads)
			}
		})
	}
}
