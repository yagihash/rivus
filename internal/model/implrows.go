package model

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
)

// A row of a function whose body a rule left out (replaces_bodies, body_replaced_types, body_replaced_packages) stands for
// it also where the function is an implementation that a call through an interface, an abstract class or a trait may reach:
// the call names the method of the interface, and the rows are looked up by the name of each implementation.

// NoteLeftOut records, for a function that is taken out of the program, the name rows are matched to it by.
func (r *Rules) NoteLeftOut(id, name string) {
	if r.leftOut == nil {
		r.leftOut = map[string]string{}
	}
	r.leftOut[id] = name
}

// ImplRow is the name of the rows that stand for the implementation of the ID of a call through an interface, or "" when
// no rule left its body out or no row says what it does (a row of sinks alone says nothing of what a call returns).
// The caller has seen that the program has no body for it.
func (r *Rules) ImplRow(id string) string {
	if r == nil {
		return ""
	}
	name, ok := r.leftOut[id]
	if !ok {
		name = unreadName(id)
	}
	if len(r.Replacing(name)) == 0 && r.ReplacedBy(id, name) == "" {
		return ""
	}
	if !r.HasModel(name) && len(r.CallSources[name]) == 0 {
		return ""
	}
	return name
}

// ImplCallNames are the names of the rows that stand for the implementations a call through the method sym may reach
// (ImplRow), for the rows of calls among them: none where the method itself has a row. A function that ImplRow names has no
// body in the program.
func (r *Rules) ImplCallNames(sym string, candidates []ir.FuncID) []string {
	if r == nil || r.HasModel(sym) {
		return nil
	}
	var out []string
	for _, id := range candidates {
		if name := r.ImplRow(string(id)); name != "" {
			out = append(out, name)
		}
	}
	return out
}

// unreadName is the name of a function that was not read at all (a declared package): its ID without type arguments.
func unreadName(id string) string {
	switch {
	case strings.Contains(id, "::"):
		return stripRustGenerics(id)
	case strings.HasPrefix(id, "package:"):
		return id
	}
	return stripBrackets(id)
}
