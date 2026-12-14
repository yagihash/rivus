package graphdb

import (
	"strconv"
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// rustAdapterClosures is a method of an adapter that holds closures (`<Filter<Map<Iter, {closure@f.rs:3:5: 3:8}>, ..> as Iterator>::count`): it
// runs the closures that the type of its receiver names. `map` and `filter` only build the adapter, so the call that drives it is where the
// closures run.
func rustAdapterClosures(in *sg.Instr) (ids []ir.FuncID, unknown, ok bool) {
	id, prog, ok := rustCallOf(in)
	if !ok || !strings.HasPrefix(id, "<") || !strings.Contains(id, "{closure@") {
		return nil, false, false
	}
	self, _, found := splitImplHead(id[:strings.LastIndex(id, ">::")+1])
	if !found || lazyAdapterMethod(id[strings.LastIndex(id, ">::")+3:]) {
		return nil, false, false
	}
	for _, at := range closurePlaces(self) {
		if f := closureAt(prog, at); f != "" {
			ids = append(ids, f)
		}
	}
	return ids, false, len(ids) > 0
}

// closurePlaces are the places that the closure types in a type name give (`{closure@fixture.rs:10:25: 10:28}` is `fixture.rs:10:25`).
func closurePlaces(t string) []string {
	var out []string
	for {
		i := strings.Index(t, "{closure@")
		if i < 0 {
			return out
		}
		t = t[i+len("{closure@"):]
		end := strings.IndexByte(t, ':')
		if end < 0 {
			return out
		}
		rest := t[end+1:]
		// file:line:col: line:col}
		sp := strings.Index(rest, ": ")
		if sp < 0 {
			return out
		}
		out = append(out, t[:end]+":"+rest[:sp])
		t = rest[sp:]
	}
}

var closureIndex sync.Map // *sg.Program -> map[string]ir.FuncID

// closureAt is the function of the closure at the place `file:line:col`, or "" when no closure of the program is there.
func closureAt(prog *sg.Program, at string) ir.FuncID {
	m, ok := closureIndex.Load(prog)
	if !ok {
		idx := map[string]ir.FuncID{}
		for _, f := range prog.Funcs {
			if f.Pos.Line > 0 && strings.Contains(f.ID, "{closure#") {
				idx[f.Pos.File+":"+strconv.Itoa(f.Pos.Line)+":"+strconv.Itoa(f.Pos.Col)] = ir.FuncID(f.ID)
			}
		}
		m, _ = closureIndex.LoadOrStore(prog, idx)
	}
	return m.(map[string]ir.FuncID)[at]
}

// lazyAdapterMethod says whether the method (written as it ends an id: `filter::<{closure@..}>`) only builds another adapter from its receiver: it
// runs nothing, so the closures that the receiver holds are not called by it.
func lazyAdapterMethod(m string) bool {
	if i := strings.Index(m, "::<"); i >= 0 {
		m = m[:i]
	}
	switch m {
	case "map", "filter", "filter_map", "flat_map", "flatten", "inspect", "take_while", "skip_while", "map_while", "scan", "enumerate", "zip",
		"chain", "rev", "take", "skip", "step_by", "peekable", "cloned", "copied", "fuse", "by_ref", "cycle", "into_iter":
		return true
	}
	return false
}
