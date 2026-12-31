package model

import "strings"

// FileNames gives what is written out for a rule file that a rule set knows by a number instead of by its path, so that
// the path is in none of the rules: whatever writes the name of a set's file out, or orders by it, asks here. The zero
// value is for rules with no such file.
type FileNames struct{ back *strings.Replacer }

// NewFileNames takes the replacer that puts the paths back where a number stands.
func NewFileNames(back *strings.Replacer) FileNames { return FileNames{back} }

// Of is s, which is a file's name or a text that has one in it, as it is written out.
func (n FileNames) Of(s string) string {
	if n.back == nil {
		return s
	}
	return n.back.Replace(s)
}

// MergeNamed is Merge for sets that know their files by number: the rules are ordered by the names, and Written gives
// them.
func MergeNamed(names FileNames, sets ...*RuleSet) *Rules {
	r := newRules()
	r.names = names
	r.addSets(sets...)
	return r
}

// Written is s, from the Origin, Name or declaration of a set of the rules, as it is written out (FileNames).
func (r *Rules) Written(s string) string {
	if r == nil {
		return s
	}
	return r.names.Of(s)
}
