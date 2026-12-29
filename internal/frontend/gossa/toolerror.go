package gossa

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// The messages of a load hold the output of the tools that `go list` runs (the C compiler, cgo, pkg-config). Those
// tools speak about any file they open and quote its lines, and the messages go into the result, so only what is about
// a file of the project is kept. What go/parser and go/types say is left as it is.

var (
	// toolMarker is how the go command heads the output of a tool it ran (at the start of a line, or of the stderr
	// that go/packages puts into an error of its own).
	toolMarker = regexp.MustCompile(`(?m)(^|stderr: )# `)
	// cgoMissing is what go/packages says, with the errors of the dependencies, when cgo gave no files.
	cgoMissing = regexp.MustCompile(`^go list failed to return CompiledGoFiles for ".*"\.$`)
	// toolSummary are lines that say nothing about any file.
	toolSummary = regexp.MustCompile(`^(\d+ (warning|error)s?( and \d+ errors?)? generated\.|compilation terminated\.|This may indicate failure to perform cgo processing;.*)$`)
	// includedFrom is what comes before the file in a line of the chain of includes.
	includedFrom = regexp.MustCompile(`^(In file included from |\s+from )`)
)

// loadPackages is packages.Load, with what trims the messages of the packages: a message is trimmed where it is copied
// into a LoadError. The error of a load that fails as a whole is trimmed here.
func loadPackages(cfg *packages.Config, patterns ...string) ([]*packages.Package, projectFiles, error) {
	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		files := projectFiles{roots: []string{resolved(cfg.Dir)}, bases: []string{cfg.Dir}}
		if msg := files.trim(err.Error()); msg != err.Error() {
			return nil, projectFiles{}, errors.New(msg)
		}
		return nil, projectFiles{}, err
	}
	roots := []string{resolved(cfg.Dir)}
	// a main module that holds the load directory is the project too (a load of one of its subdirectories)
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		if m := p.Module; m != nil && m.Main && m.Dir != "" && !slices.Contains(roots, m.Dir) {
			if dir := resolved(m.Dir); !slices.Contains(roots, dir) && Within(dir, roots[0]) {
				roots = append(roots, dir)
			}
		}
	})
	// Every name is tried from every directory of a package of the project, not only of the package that holds the
	// message: go list copies the output for a dependency into the errors of its importer.
	files := projectFiles{roots: roots, bases: []string{cfg.Dir}, packages: map[string]bool{}, trimmed: map[string]string{}}
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		if dir := packageDir(p); dir != "" && files.inside(resolved(dir)) {
			files.bases = append(files.bases, dir)
			files.packages[p.PkgPath] = true
		}
	})
	return pkgs, files, nil
}

// Within says whether path is root or inside it. Both are absolute, with their symbolic links followed.
func Within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && filepath.IsLocal(rel)
}

// projectFiles tells which lines of a tool's output are about a file of the project.
type projectFiles struct {
	// roots are the directories of the project, with their symbolic links followed.
	roots []string
	// bases are the directories that a relative file name in the output may start from.
	bases []string
	// packages are the import paths of the packages of the project. A tool names a file from the directory it ran in,
	// so a relative name counts only under the header of one of them.
	packages map[string]bool
	// trimmed holds what trim made of a message: the message of a broken package is copied to every package that
	// imports it, and each trim looks up the names in every base. No lock: the loads that share it run one after
	// the other (Session).
	trimmed map[string]string
}

// trim returns msg without the lines that are not about the project, and says how many were left out. A message
// that no tool wrote is returned as it is.
func (f projectFiles) trim(msg string) string {
	if !toolMarker.MatchString(msg) && !cgoMissing.MatchString(strings.SplitN(msg, "\n", 2)[0]) {
		return msg
	}
	if out, ok := f.trimmed[msg]; ok {
		return out
	}
	var kept []string
	left := 0
	header, last := true, false
	// ours says that the output is that of a package of the project
	ours, named := false, false
	for i, line := range strings.Split(strings.TrimRight(msg, "\n"), "\n") {
		keep := false
		switch {
		// the lines that the go command and go/packages head the output with; later, a line of this shape may be
		// a line of a file
		case header && (strings.HasPrefix(line, "# ") || cgoMissing.MatchString(line) || i == 0 && toolMarker.MatchString(line)):
			keep = true
			if _, pkg, ok := strings.Cut(line, "# "); ok && !named {
				pkg, _, _ = strings.Cut(pkg, " ")
				ours, named = f.packages[pkg], true
			}
		case toolSummary.MatchString(line):
			header, keep = false, true
		case includedFrom.MatchString(line):
			header, last = false, f.about(includedFrom.ReplaceAllString(line, ""), ours)
			keep = last
		case strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t"):
			// an excerpt goes with the line above it
			header, keep = false, last
		default:
			header, last = false, f.about(line, ours)
			keep = last
		}
		if keep {
			kept = append(kept, line)
		} else {
			left++
		}
	}
	if left > 0 {
		kept = append(kept, fmt.Sprintf("[%d line(s) that are not about a file of the project are left out]", left))
	}
	out := strings.Join(kept, "\n")
	if f.trimmed != nil {
		f.trimmed[msg] = out
	}
	return out
}

// about says whether a line starts with the name of a file of the project followed by a place (`file:line:` or
// `file: In function`). A name may hold a colon, so every reading of the line that names a file has to be inside.
func (f projectFiles) about(line string, relative bool) bool {
	found := false
	for i := 0; i < len(line); i++ {
		if line[i] != ':' || !isPlace(line[i+1:]) {
			continue
		}
		name := line[:i]
		var candidates []string
		if filepath.IsAbs(name) {
			candidates = []string{name}
		} else if relative {
			for _, base := range f.bases {
				// not only Join: it takes ".." away before the links on the way are followed
				candidates = append(candidates, base+string(filepath.Separator)+name, filepath.Join(base, name))
			}
		}
		for _, c := range candidates {
			real, err := filepath.EvalSymlinks(c)
			if err != nil {
				continue
			}
			if st, err := os.Stat(real); err != nil || st.IsDir() {
				continue
			}
			if !f.inside(real) {
				return false
			}
			found = true
		}
	}
	return found
}

func (f projectFiles) inside(path string) bool {
	for _, root := range f.roots {
		if Within(root, path) {
			return true
		}
	}
	return false
}

func isPlace(rest string) bool {
	return rest != "" && rest[0] >= '0' && rest[0] <= '9' ||
		strings.HasPrefix(rest, " In ") || strings.HasPrefix(rest, " At top level")
}
