package model

import (
	"slices"
	"strings"
)

// FieldsNamed is, by type, the fields that a BySpecificity rule of their own names (`field: T.F`, with labels or none). A
// value of the type that is a source as a whole does not give its labels to what is read from these fields: the rules of
// the field (FieldSources) say alone what is read there.
func FieldsNamed(rows map[string][]Source) map[string]map[string]bool {
	var out map[string]map[string]bool
	for key, rs := range rows {
		i := strings.LastIndexByte(key, '.')
		if i <= 0 || key[i:] == ".*" || !slices.ContainsFunc(rs, func(s Source) bool { return s.BySpecificity }) {
			continue
		}
		if out == nil {
			out = map[string]map[string]bool{}
		}
		if out[key[:i]] == nil {
			out[key[:i]] = map[string]bool{}
		}
		out[key[:i]][key[i+1:]] = true
	}
	return out
}

// SaysFieldNone says whether a field has a row of its own without labels (`field: T.F` with `value_from: none`).
func SaysFieldNone(rows map[string][]Source) bool {
	named := FieldsNamed(rows)
	for typ, fields := range named {
		for f := range fields {
			if slices.ContainsFunc(rows[typ+"."+f], func(s Source) bool { return s.BySpecificity && len(s.Labels) == 0 }) {
				return true
			}
		}
	}
	return false
}

// FieldSources is the rules that make a read of the field key ("pkg.Type.field") a source, rows being the field rules by
// their Field. It is the one place where the rules of a field meet those of every field of its type ("pkg.Type.*").
//
// The rules of both add up, except where both are BySpecificity: then those of the field decide alone, and one of them
// without labels says that the read is not a source.
func FieldSources(rows map[string][]Source, key string) []Source {
	own := rows[key]
	var every []Source
	if i := strings.LastIndexByte(key, '.'); i > 0 {
		every = rows[key[:i]+".*"]
	}
	named := slices.ContainsFunc(own, func(s Source) bool { return s.BySpecificity })
	if named {
		every = slices.DeleteFunc(slices.Clone(every), func(s Source) bool { return s.BySpecificity })
	}
	// a rule without labels, of the field or of every field, makes no source
	return slices.DeleteFunc(slices.Concat(own, every), func(s Source) bool { return len(s.Labels) == 0 })
}
