package modelfile

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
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

// MovesNone says whether the row says `moves: none`, which no flow can be added to, and whether a row of a user's can
// stand in for it and lose nothing: it comes from bundled files alone and says nothing else.
func (r *Row) MovesNone() (said, replaceable bool) {
	replaceable = true
	for _, p := range r.Parts {
		said = said || p.Moves.None
		for _, f := range facts(p.Effects) {
			replaceable = replaceable && f.key == stillness
		}
		replaceable = replaceable && p.File.Bundled
	}
	return said, said && replaceable
}

// ChecksPartOf says whether a check of the row is on only a part of what one of the flows that write to the places of to
// would write, which refuses the row that such a flow is added to. to is as a model file of the language writes it.
func (r *Row) ChecksPartOf(language string, to []string) bool {
	for _, s := range to {
		if language == "rust" {
			s = ReceiverAsArg0(s)
		}
		dest, ok := splitPosition(s)
		checks := r.unmoved
		for _, p := range r.Parts {
			checks = append(slices.Clip(checks), p.AddsCheck...)
		}
		for _, c := range checks {
			if _, part := covers(c.At, dest); ok && part {
				return true
			}
		}
	}
	return false
}

// stillness is the key of the fact that `moves: none` is.
var stillness = facts(Effects{Moves: Moves{None: true}})[0].key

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
	if e.ValueFromNone > 0 {
		add("value_from", "none", "none") // not the line: the same said twice is one fact
	}
	for _, c := range e.AddsCheck {
		add("adds_check", c.Label+at(&c.At), c)
	}
	for _, c := range e.RemovesCheck {
		add("removes_check", c.Label+at(&c.At), c)
	}
	for _, u := range e.UsedAs {
		where := at(&u.At)
		if u.OnReturn {
			where += " on return"
		}
		add("used_as", u.Label+where, u)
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
	for _, f := range e.SharedFields { // one fact each: the parts of a row take the union of the fields
		add("shared_fields", strconv.Itoa(f), f)
	}
	for _, c := range e.Callbacks {
		add("callbacks", "at "+c.FunctionAt.Text, c)
	}
	for _, c := range e.Calls {
		add("calls", c.name(), c)
	}
	return out
}
