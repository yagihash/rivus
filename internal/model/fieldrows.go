package model

import (
	"slices"
	"strings"
)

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
