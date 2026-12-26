package main

import (
	"cmp"
	"slices"

	"go.yaml.in/yaml/v4"
)

// firstKeys are the keys that a reader looks for, in the order that they stand in a mapping: what the file is, then what
// a row is about, then what it says. The other keys follow by name.
var firstKeys = []string{
	// a file
	"rule_set", "model", "language", "library", "read_impls", "bodies", "checked", "rules", "facts", "entries", "record_only",
	// what a row is about
	"rule", "pair", "symbol", "type", "function", "package", "versions",
	// what it says
	"value_from", "moves", "used_as", "pairs", "at", "from", "to",
}

// orderKeys puts the keys of every mapping in n in the order of firstKeys. The comments go with their nodes.
func orderKeys(n *yaml.Node) {
	for _, child := range n.Content {
		orderKeys(child)
	}
	if n.Kind != yaml.MappingNode {
		return
	}
	rank := func(key string) int {
		if i := slices.Index(firstKeys, key); i >= 0 {
			return i
		}
		return len(firstKeys)
	}
	pairs := slices.Collect(slices.Chunk(slices.Clone(n.Content), 2))
	slices.SortStableFunc(pairs, func(a, b []*yaml.Node) int {
		return cmp.Or(cmp.Compare(rank(a[0].Value), rank(b[0].Value)), cmp.Compare(a[0].Value, b[0].Value))
	})
	n.Content = slices.Concat(pairs...)
}
