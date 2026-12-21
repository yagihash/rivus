// Package extractstats is what the extraction of each language cost: the time of its stages and, for each package, the
// files, the functions that were made and the bytes of IR that they took. The files are not counted the same way in every
// language: Dart counts the files that were read, Go and Rust the files that hold a function.
//
// An extractor that is a process of its own (Dart, Rust) says it on its standard error, on one line that starts with
// Prefix; the standard error also carries what the compiler and the code of the project print, so the line is checked
// here, where it comes in. The Go code is read in the process, which counts it itself.
package extractstats

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode"
)

// Prefix is what the line of an extractor starts with.
const Prefix = "rivus-extract-stats: "

const (
	// TopPackages is how many packages a result names: a project can have hundreds of dependencies.
	TopPackages = 20
	maxLine     = 4 << 20
	maxName     = 200
	maxStages   = 16
)

// Package is what one package took.
type Package struct {
	Package   string `json:"package"`
	Dep       bool   `json:"dep,omitempty"`
	Files     int    `json:"files"`
	Functions int    `json:"functions"`
	// IRBytes is 0 for Go, which makes no stream.
	IRBytes int64 `json:"ir_bytes,omitempty"`
}

// Language is stats.extract: one language of a run.
type Language struct {
	Language string `json:"language"`
	// StageMilli is the time of each stage, by its name. A clock.
	StageMilli map[string]int64 `json:"stage_ms"`
	// Packages, Files and Functions count all of the packages; TopPackages names the largest of them.
	Packages    int       `json:"packages"`
	Files       int       `json:"files"`
	Functions   int       `json:"functions"`
	TopPackages []Package `json:"top_packages"`
}

// New totals the packages of a language and keeps the largest (by the bytes of IR, then by the functions).
func New(language string, stageMilli map[string]int64, pkgs []Package) Language {
	l := Language{Language: language, StageMilli: stageMilli, Packages: len(pkgs)}
	for _, p := range pkgs {
		l.Files += p.Files
		l.Functions += p.Functions
	}
	pkgs = slices.Clone(pkgs)
	sort.Slice(pkgs, func(i, j int) bool {
		a, b := pkgs[i], pkgs[j]
		return cmp.Or(cmp.Compare(b.IRBytes, a.IRBytes), cmp.Compare(b.Functions, a.Functions), cmp.Compare(a.Package, b.Package), compareBool(a.Dep, b.Dep)) < 0
	})
	if len(pkgs) > TopPackages {
		pkgs = pkgs[:TopPackages]
	}
	l.TopPackages = append([]Package{}, pkgs...)
	return l
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case b:
		return -1
	}
	return 1
}

// ErrNoLine says that the extractor wrote no line (an extractor that the user gave may not).
var ErrNoLine = errors.New("no " + strings.TrimSpace(Prefix) + " line")

// Parse reads the last line of the standard error that starts with Prefix. The names are made safe to print.
func Parse(language string, stderr []byte) (Language, error) {
	i := bytes.LastIndex(stderr, []byte("\n"+Prefix))
	switch {
	case i >= 0:
		stderr = stderr[i+1:]
	case !bytes.HasPrefix(stderr, []byte(Prefix)):
		return Language{}, ErrNoLine
	}
	line, _, _ := bytes.Cut(stderr[len(Prefix):], []byte("\n"))
	if len(line) > maxLine {
		return Language{}, fmt.Errorf("the line of the extraction stats is %d bytes, more than %d", len(line), maxLine)
	}
	var in struct {
		StageMilli map[string]int64 `json:"stage_ms"`
		Packages   []Package        `json:"packages"`
	}
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return Language{}, fmt.Errorf("the line of the extraction stats: %w", err)
	}
	if len(in.StageMilli) > maxStages {
		return Language{}, fmt.Errorf("the line of the extraction stats has %d stages, more than %d", len(in.StageMilli), maxStages)
	}
	stages := map[string]int64{}
	for name, ms := range in.StageMilli {
		if ms < 0 {
			return Language{}, fmt.Errorf("the line of the extraction stats has a negative time")
		}
		stages[clean(name)] = ms
	}
	for i := range in.Packages {
		p := &in.Packages[i]
		if p.Files < 0 || p.Functions < 0 || p.IRBytes < 0 {
			return Language{}, fmt.Errorf("the line of the extraction stats has a negative count")
		}
		p.Package = clean(p.Package)
	}
	return New(language, stages, in.Packages), nil
}

// Without removes the lines of stats from a standard error that is shown to the user.
func Without(stderr []byte) []byte {
	var out []byte
	for line := range bytes.Lines(stderr) {
		if !bytes.HasPrefix(line, []byte(Prefix)) {
			out = append(out, line...)
		}
	}
	return out
}

// clean removes the control and format characters of a name that an extractor gave, and cuts it.
func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
	if len(s) > maxName {
		s = strings.ToValidUTF8(s[:maxName], "")
	}
	return s
}

// Lines is what -verbose and rivus index print: the stages, then the largest packages.
func (l Language) Lines() []string {
	var stages []string
	for name, ms := range l.StageMilli {
		stages = append(stages, fmt.Sprintf("%s %d ms", name, ms))
	}
	slices.Sort(stages)
	out := []string{fmt.Sprintf("%s: %s; %d packages, %d files, %d functions", l.Language, strings.Join(stages, ", "), l.Packages, l.Files, l.Functions)}
	for _, p := range l.TopPackages {
		s := fmt.Sprintf("  %s: %d files, %d functions", p.Package, p.Files, p.Functions)
		if p.IRBytes > 0 {
			s += fmt.Sprintf(", %d bytes of IR", p.IRBytes)
		}
		if p.Dep {
			s += " (dependency)"
		}
		out = append(out, s)
	}
	return out
}
