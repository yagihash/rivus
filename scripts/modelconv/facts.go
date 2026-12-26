package main

import (
	"reflect"

	"github.com/yagihash/rivus/internal/model"
)

// factKeys are the sections of a rule file whose rows a model file says as items of `facts`.
var factKeys = []string{"config_reads", "globals", "roles", "runs"}

// facts converts the rows of those sections.
func (c *converter) facts() []map[string]any {
	var out []map[string]any
	c.done.ConfigReads = factItems(c, &out, "config_reads", c.rs.ConfigReads, "function", map[string]any{"reads_config": true})
	c.done.Globals = factItems(c, &out, "globals", c.rs.Globals, "global", nil)
	c.done.Roles = factItems(c, &out, "roles", c.rs.Roles, "function", nil)
	c.done.Runs = factItems(c, &out, "runs", c.rs.Runs, "function", nil)
	return out
}

// factItems adds one item for each row to out, and returns the rows that were converted. An item has the keys of its
// row, with the symbol under `name`, and those of `more`: the reader refuses a key that it does not know. An item has no place for where a
// row comes from, so a row that says more of that than provenance drops is left out and counted.
func factItems[T any](c *converter, out *[]map[string]any, section string, rows []T, name string, more map[string]any) (done []T) {
	for i, row := range rows {
		said, unknown := provenance(reflect.ValueOf(row).FieldByName("Provenance").Interface().(model.Provenance))
		for key := range said {
			unknown = append(unknown, key)
		}
		if len(unknown) > 0 {
			for _, k := range unknown {
				c.left[k]++
			}
			continue
		}
		item := map[string]any{}
		for _, key := range setKeys(row) {
			if key == "symbol" {
				item[name] = fieldOf(row, key)
			} else {
				item[key] = fieldOf(row, key)
			}
		}
		for k, v := range more {
			item[k] = v
		}
		*out = append(*out, item)
		c.from = rowRef{section, i}
		c.note(item)
		done = append(done, row)
	}
	return done
}
