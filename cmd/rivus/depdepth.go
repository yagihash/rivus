package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/goenv"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"golang.org/x/tools/go/packages"
)

// depDepthSet is the rule set of the Go dependencies that are N imports or more away from the project (-dep-depth N):
// each is declared as -body-replaced declares it, so the report, the extractor and the graph key see one mechanism.
// The project is what gossa takes as the project (gossa.ProjectModule: the main module(s) and the modules a replace
// points to by a directory, minus the packages under -dep-dir) and the packages asked for; a package that the project imports is at depth 1, the package
// that one imports is at depth 2, by the shortest chain. The standard library is not counted (it is never read).
// nil when the flag is not given.
func (o *analyzeOpts) depDepthSet(patterns []string) (*model.RuleSet, error) {
	c := &o.common
	if c.depLimit == 0 {
		return nil, nil
	}
	if c.depLimit < 0 {
		return nil, fmt.Errorf("-dep-depth: %d is not a depth (1 or more; 0 reads every body, as without the flag)", c.depLimit)
	}
	if c.noDeps {
		return nil, nil // nothing of the dependencies is read: there is nothing to leave out
	}
	langs, err := o.languages()
	if err != nil {
		return nil, err
	}
	if len(langs) > 0 && !hasGoLang(langs) {
		return nil, nil
	}
	env, err := c.goEnv()
	if err != nil {
		return nil, err
	}
	pkgs, err := goDepsBeyond(env, c.dir, patterns, c.tests, c.depLimit, c.depDirs)
	if err != nil {
		noteOldGo(c, []ir.LoadError{{Message: err.Error()}})
		return nil, fmt.Errorf("-dep-depth: %w", err)
	}
	rs := &model.RuleSet{Origin: flagDepDepth, From: model.FromDepDepth, DefaultOrigin: model.OriginHuman}
	reason := fmt.Sprintf("%d or more imports away from the project (-dep-depth %d): the model is taken to stand for the body; nothing was checked", c.depLimit, c.depLimit)
	for _, p := range pkgs {
		if err := model.CheckPackage(p); err != nil {
			return nil, fmt.Errorf("-dep-depth: %w", err)
		}
		rs.BodyReplaced = append(rs.BodyReplaced, model.BodyReplaced{Package: p, Reason: reason})
	}
	return rs, nil
}

// flagDepDepth is the name of the declarations that -dep-depth makes.
const flagDepDepth = "-dep-depth"

func hasGoLang(langs []string) bool {
	for _, l := range langs {
		if l == "go" {
			return true
		}
	}
	return false
}

type listedPkg struct {
	ImportPath string
	Imports    []string
	ImportMap  map[string]string
	Standard   bool
	Dir        string
	DepOnly    bool
	Module     *packages.Module
}

// goDepsBeyond lists the import paths of the non-standard packages that are at least depth imports from the
// project (as depDepthSet says), sorted.
func goDepsBeyond(env goenv.Env, dir string, patterns []string, tests bool, depth int, depDirs []string) ([]string, error) {
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	args := []string{"list", "-e", "-deps", "-json=ImportPath,Imports,ImportMap,Standard,Module,Dir,DepOnly"}
	if tests {
		args = append(args, "-test")
	}
	args = append(args, "--")
	args = append(args, patterns...)
	cmd := env.Command(context.Background(), dir, args...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("go list: %v: %s", err, strings.TrimSpace(tailOf(errb.String())))
	}
	return depthBeyond(&out, depth, gossa.DepDirFilter(dir, depDirs))
}

// depthBeyond reads the stream of `go list -json` and applies the rule of depDepthSet.
func depthBeyond(r io.Reader, depth int, inDepDir func(string) bool) ([]string, error) {
	// a test variant is "p [p.test]": it is the package p
	base := func(id string) string {
		if i := strings.Index(id, " ["); i >= 0 {
			return id[:i]
		}
		return id
	}
	pkgs := map[string]*listedPkg{}
	dec := json.NewDecoder(r)
	for dec.More() {
		var p listedPkg
		if err := dec.Decode(&p); err != nil {
			return nil, err
		}
		id := base(p.ImportPath)
		if strings.HasSuffix(id, ".test") {
			continue
		}
		if old := pkgs[id]; old != nil {
			old.Imports = append(old.Imports, p.Imports...) // the variant with tests imports more
			continue
		}
		pkgs[id] = &p
	}
	dist := map[string]int{}
	var queue []string
	for id, p := range pkgs {
		if !p.DepOnly || (gossa.ProjectModule(p.Module) && !inDepDir(p.Dir)) {
			dist[id] = 0
			queue = append(queue, id)
		}
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		p := pkgs[id]
		for _, imp := range p.Imports {
			if m, ok := p.ImportMap[imp]; ok {
				imp = m
			}
			imp = base(imp)
			if _, seen := dist[imp]; seen || pkgs[imp] == nil {
				continue
			}
			dist[imp] = dist[id] + 1
			queue = append(queue, imp)
		}
	}
	var out []string
	for id, d := range dist {
		if d >= depth && !pkgs[id].Standard {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out, nil
}
