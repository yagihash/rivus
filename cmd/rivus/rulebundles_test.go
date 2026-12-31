package main

import (
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/packs"
)

// A pack for the same library as telePack that replaces no body, so it is added after the code is read. Its row has a `with`
// that does not fill the callback.
const teleRowsPack = `model: rivus/go/tele-rows
language: go
library: {module: example.com/tele}
checked: [{package: example.com/tele, versions: ">=1.0.0 <2.0.0", checked_with: v1.2.0, how: snippets, "on": "2026-01-01"}]
entries:
  - function: example.com/tele.Exec
    used_as: [{label: process.program, at: arg0}]
  - function: example.com/tele.Each
    calls: [{function_at: arg0, with: [recv], params: 2}]
`

const userRows = `model: test/user
language: go
library: {module: example.com/mine}
bodies: {default: replaced_by_rows, packages: [example.com/mine], reason: r}
entries:
  - function: example.com/mine.Each
    calls: [{function_at: arg0, with: [recv], params: 2}]
`

// stagedRules adds the rule sets of one run in the stages a run has: the base before the code is read (with the sets that
// flags make), the replacement pack during the read, the other packs after it.
func stagedRules(t *testing.T, c *common) (*model.Rules, []model.SetFrom) {
	t.Helper()
	dep := &model.RuleSet{Origin: flagDepDepth, From: model.FromDepDepth, DefaultOrigin: model.OriginHuman,
		BodyReplaced: []model.BodyReplaced{{Package: "example.com/deep", Reason: "r"}}}
	o := withRun(analyzeOpts{common: *c})
	if err := o.startReplacing(); err != nil {
		t.Fatal(err)
	}
	rules, err := o.loadRulesBeforeRead(dep)
	if err != nil {
		t.Fatal(err)
	}
	// what the loader holds from before the read
	skips := rules.SkipsPackage
	present := packs.PresentGo(&packs.GoBuild{
		PackageModules: map[string]string{"example.com/tele": "example.com/tele"},
		ModuleVersions: map[string]string{"example.com/tele": "v1.2.0"},
	})
	sets, err := o.replacing.decide(model.LangGo, present)
	if err != nil {
		t.Fatal(err)
	}
	if err := o.addPackSets(rules, sets); err != nil {
		t.Fatal(err)
	}
	// -read-declared-bodies and the reading of what no row stands for both read it
	if !o.readDeclared && !o.readUnmodeled && !skips("example.com/tele") {
		t.Error("a method value taken before the packs were added does not see them")
	}
	after, err := o.loadPacks(present, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := o.addPackSets(rules, o.notAdded(after)); err != nil {
		t.Fatal(err)
	}
	var sources []model.SetFrom
	for _, set := range o.bundles.all {
		if set.From != model.FromBuiltin {
			sources = append(sources, set.From)
		}
	}
	*c = o.common
	return rules, sources
}

// What the three stages make is what the same rule sets make when they are all given from the start.
func TestStagedRulesAreTheRulesOfAllSets(t *testing.T) {
	shipPacks(t, telePack, teleRowsPack)
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{".rivus/rules/proj.yaml": "model: test/proj\nlanguage: go\nentries: []\n", "user.yaml": userRows})
	user := filepath.Join(dir, "user.yaml")

	for name, set := range map[string]func(c *common){
		"plain":                func(c *common) {},
		"read-declared-bodies": func(c *common) { c.readDeclared = true },
		"read-unmodeled":       func(c *common) { c.readUnmodeled = true },
	} {
		t.Run(name, func(t *testing.T) {
			c := *withRead(common{dir: dir, rules: multiFlag{user}, bodyReplaced: multiFlag{"example.com/flagged"}})
			set(&c)
			got, sources := stagedRules(t, &c)
			if want := []model.SetFrom{model.FromProject, model.FromUser, model.FromDepDepth, model.FromBodyReplaced, model.FromPack, model.FromPack}; !slices.Equal(sources, want) {
				t.Errorf("sources of the bundles = %v, want %v", sources, want)
			}

			all, err := builtin.Load()
			if err != nil {
				t.Fatal(err)
			}
			shipped, err := loadShippedPacks(builtin.All)
			if err != nil {
				t.Fatal(err)
			}
			var models []*modelfile.Parsed
			var files []modelfile.File
			for _, p := range shipped {
				models = append(models, p.Model())
			}
			paths := []string{filepath.Join(dir, ".rivus", "rules", "proj.yaml"), user}
			// the run knows the user's files by numbers, in the order of the paths, and its rules hold their names
			numbers := []string{"#file000000", "#file000001"}
			var pairs []string
			for i, path := range paths {
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				files = append(files, modelfile.File{Name: numbers[i], Data: data})
				pairs = append(pairs, numbers[i], path)
			}
			layered, err := builtin.LayerPacks(models, files, modelfile.Options{})
			if err != nil {
				t.Fatal(err)
			}
			for i, path := range paths {
				rs, err := layered.UserRuleSet(numbers[i])
				if err != nil {
					t.Fatal(err)
				}
				rs.Project = path != user
				all = append(all, rs)
			}
			flagged, err := c.bodyReplacedSet()
			if err != nil {
				t.Fatal(err)
			}
			all = append(all, &model.RuleSet{Origin: flagDepDepth, From: model.FromDepDepth, DefaultOrigin: model.OriginHuman,
				BodyReplaced: []model.BodyReplaced{{Package: "example.com/deep", Reason: "r"}}}, flagged)
			for _, p := range shipped[:2] {
				rs, err := layered.RuleSet(p.File())
				if err != nil {
					t.Fatal(err)
				}
				all = append(all, rs)
			}
			for _, rs := range all {
				switch {
				case rs.From != 0:
				case rs.Pack != nil:
					rs.From = model.FromPack
				case rs.Project:
					rs.From = model.FromProject
				case rs.Origin == numbers[1]:
					rs.From = model.FromUser
				default:
					rs.From = model.FromBuiltin
				}
			}
			want := model.MergeNamed(model.NewFileNames(strings.NewReplacer(pairs...)), all...)
			if c.readDeclared {
				// the four declarations: the user's, -dep-depth, -body-replaced and the replacement pack's
				if c.declIgnored != 4 {
					t.Errorf("declarations left out = %d, want 4", c.declIgnored)
				}
				want = want.WithDeclarations(nil, nil)
				want.ReadAllBodies()
			}
			if c.readUnmodeled {
				want.ReadUnmodeled()
			}
			// a strings.Replacer is built when it is first asked: both are, so that the same names compare equal
			got.Written("")
			want.Written("")
			if !reflect.DeepEqual(got, want) {
				t.Errorf("the staged rules differ from the rules of all the sets:\n%d sets, %d declarations\nwant %d sets, %d declarations",
					len(got.Sets), len(got.Declared), len(want.Sets), len(want.Declared))
			}
		})
	}
}

// The rules are made anew at every stage; a warning is told when its rows come in, and only then.
func TestRebuiltRulesWarnOnce(t *testing.T) {
	shipPacks(t, telePack, teleRowsPack)
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"user.yaml": userRows})

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	defer func() { os.Stderr = old }()
	os.Stderr = w
	read := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		read <- string(b)
	}()
	stagedRules(t, withRead(common{dir: dir, rules: multiFlag{filepath.Join(dir, "user.yaml")}}))
	os.Stderr = old
	w.Close()
	out := <-read
	for _, symbol := range []string{"example.com/mine.Each", "example.com/tele.Each"} {
		if n := strings.Count(out, symbol+" calls[0]"); n != 1 {
			t.Errorf("the warning of %s is told %d times, want once:\n%s", symbol, n, out)
		}
	}
}
