package modelfile

import (
	"cmp"
	"slices"
	"sync/atomic"
)

// Parsed is one file read alone: what it says, and what is wrong with it by itself. Nothing changes it after Parse, so
// that the sets of many runs can hold one: Assemble, Set.Layer and Layered.RuleSet only read it.
type Parsed struct {
	file  File
	model *Model
	rules *RuleFile
	errs  Errors
	refs  []labelRef // for the checks of the labels, which need every file
}

var bundledParses atomic.Int64

// BundledParses is how many bundled files this process has parsed: for the tests that no run reads one a second time.
func BundledParses() int { return int(bundledParses.Load()) }

// Parse reads one file.
func Parse(f File) *Parsed {
	if f.Bundled {
		bundledParses.Add(1)
	}
	r := &reader{file: f.Name, bundled: f.Bundled}
	m, rf := r.read(f.Data)
	return &Parsed{file: f, model: m, rules: rf, errs: r.errs, refs: r.refs}
}

// File is the file that was parsed.
func (p *Parsed) File() File { return p.file }

// Assemble is Load of files that are parsed already.
func Assemble(files []*Parsed) (*Set, error) {
	set := &Set{}
	var errs Errors
	var refs []labelRef
	for _, p := range files {
		if p.model != nil {
			set.Models = append(set.Models, p.model)
		}
		if p.rules != nil {
			set.Rules = append(set.Rules, p.rules)
		}
		errs = append(errs, p.errs...)
		refs = append(refs, p.refs...)
	}
	if len(errs) == 0 {
		errs = check(set, refs)
	}
	if len(errs) > 0 {
		order := map[string]int{}
		for i, p := range files {
			order[p.file.Name] = i
		}
		slices.SortStableFunc(errs, func(a, b *Error) int {
			return cmp.Or(cmp.Compare(order[a.File], order[b.File]), cmp.Compare(a.Line, b.Line))
		})
		return nil, errs
	}
	return set, nil
}
