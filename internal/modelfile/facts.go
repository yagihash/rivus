package modelfile

import (
	"encoding/json"
	"fmt"
	"slices"
)

// fact is one thing that a row says about its function. Two facts are the same when every field of theirs is; text is
// what a warning calls it.
type fact struct{ key, text string }

// canonical is v written out with what its pointers point to, to compare two items of files.
func canonical(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("modelfile: %v", err)) // the items are plain data
	}
	return string(b)
}

func facts(e Effects) []fact {
	var out []fact
	add := func(kind, text string, v any) { out = append(out, fact{kind + " " + canonical(v), kind + " " + text}) }
	at := func(p *Position) string {
		if p == nil {
			return ""
		}
		return " at " + p.Text
	}
	for _, u := range e.ValueFrom {
		add("value_from", u.Label+at(u.At), u)
	}
	for _, c := range e.AddsCheck {
		add("adds_check", c.Label+at(&c.At), c)
	}
	for _, c := range e.RemovesCheck {
		add("removes_check", c.Label+at(&c.At), c)
	}
	for _, u := range e.UsedAs {
		add("used_as", u.Label+at(&u.At), u)
	}
	if e.Moves.None {
		add("moves", "none", "none")
	}
	for _, f := range e.Moves.Flows {
		add("moves", f.From.Text+" -> "+f.To.Text, f)
	}
	for _, f := range e.NumericMoves {
		add("numeric_moves", f.From.Text+" -> "+f.To.Text, f)
	}
	if e.Reorders {
		add("reorders", "true", true)
	}
	if len(e.SharedFields) > 0 {
		fields := slices.Sorted(slices.Values(e.SharedFields)) // the order says nothing
		add("shared_fields", canonical(fields), fields)
	}
	for _, c := range e.Callbacks {
		add("callbacks", "at "+c.FunctionAt.Text, c)
	}
	for _, c := range e.Calls {
		add("calls", c.name(), c)
	}
	return out
}
