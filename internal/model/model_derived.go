package model

import (
	"sort"
	"strings"
)

// DerivedLabel is the label that a sanitizer with `neutralises` gives to the value that it lets through.
type DerivedLabel struct {
	// From are the labels that the sanitizers that give it drop: a sink takes the derived label only if it takes one of them.
	From []string
	// Neutralises are the categories of the sinks that do not accept it. Two rows that give the same label to
	// different categories leave only those that both have (a claim that hides a flow needs both rows).
	Neutralises []string
}

func (r *Rules) addDerived(s Sanitizer) {
	for _, a := range s.Adds {
		r.Added[a] = true
	}
	if s.Neutralises == nil {
		return
	}
	for _, a := range s.Adds {
		d := r.Derived[a]
		if d == nil {
			r.Derived[a] = &DerivedLabel{From: append([]string(nil), s.Drops...), Neutralises: append([]string(nil), *s.Neutralises...)}
			continue
		}
		for _, f := range s.Drops {
			if !contains(d.From, f) {
				d.From = append(d.From, f)
			}
		}
		var keep []string
		for _, c := range d.Neutralises {
			if contains(*s.Neutralises, c) {
				keep = append(keep, c)
			}
		}
		d.Neutralises = keep
	}
}

// ChainsOnto says whether a value with the label (a label that a scoped sanitizer gave, or several: `a&b`) goes through another
// sanitizer that drops the labels `drops`: the sanitizer drops what the first one dropped, so it adds its own label to the value.
func (r *Rules) ChainsOnto(label string, drops []string) bool {
	if r == nil || len(r.Derived) == 0 {
		return false
	}
	for _, part := range strings.Split(label, "&") {
		d := r.Derived[part]
		if d == nil {
			return false
		}
		for _, f := range d.From {
			for _, x := range drops {
				if x == "*" || x == f {
					return true
				}
			}
		}
	}
	return false
}

// ChainLabel is the label of a value that has the label and goes through a sanitizer that adds `add`: the names in order, once each.
func (r *Rules) ChainLabel(label, add string) string {
	parts := strings.Split(label, "&")
	if !contains(parts, add) {
		parts = append(parts, add)
	}
	sort.Strings(parts)
	return strings.Join(parts, "&")
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}
