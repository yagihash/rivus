package main

import (
	"slices"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/modelfile"
)

// callItems are the rows of calls of a function as a model file writes them, and what of them it cannot say.
func callItems(calls []model.CallRow) (items []map[string]any, unknown []string) {
	for _, c := range calls {
		item := map[string]any{}
		for _, key := range setKeys(c) {
			name, ok := modelfile.CallKey(key)
			if !ok {
				unknown = append(unknown, "calls with "+key)
				continue
			}
			item[name] = fieldOf(c, key)
		}
		// an empty entry stands for a parameter that is given nothing, which only the form that numbers them can say
		if slices.Contains(c.With, "") {
			with := make([]map[string]any, len(c.With))
			for i, from := range c.With {
				if from == "" {
					from = "none"
				}
				with[i] = map[string]any{"param": i, "from": from}
			}
			item["with"] = with
		}
		items = append(items, item)
	}
	return items, unknown
}
