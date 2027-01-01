package ir

import (
	"regexp"
	"strconv"
	"strings"
)

// envType is the type of the environment of a closure of Rust: where the closure is written.
var envType = regexp.MustCompile(`^\{closure@(.+):(\d+):(\d+): \d+:\d+\}$`)

// IsEnvType reports whether a type is the environment of a closure of Rust.
func IsEnvType(t string) bool { return strings.HasPrefix(t, "{closure@") && envType.MatchString(t) }

// ParentFuncIDs are the IDs that a function can be told by, from itself to the function around it: a closure and a local
// function are named after the function they are in with a trailing "$" and a number (Dart: `f$1`, `f$1$2`). A name that
// has a "$" of its own (a generated `_$FromJson`, `a$b`) is not cut there: only a trailing "$<digits>" is taken off, one at a time.
func ParentFuncIDs(id string) []string {
	out := []string{id}
	for {
		i := strings.LastIndex(id, "$")
		if i < 0 || i == len(id)-1 {
			return out
		}
		digits := id[i+1:]
		for _, c := range digits {
			if c < '0' || c > '9' {
				return out
			}
		}
		id = id[:i]
		out = append(out, id)
	}
}

// IsClosureID reports whether a function is a closure (Rust names it `path::{closure#n}`).
func IsClosureID(id string) bool { return strings.Contains(id, "{closure#") }

// ClosureIndex finds the function of a closure by the type of its environment. A closure that captured
// values is not a make_closure in Rust: it is an alloc of the type `{closure@file:line:col: ...}`, and the
// function of the closure is the one at that place. It is the one rule that says which function an alloc
// of an environment is the value of (the graph of the analysis and the narrowing of the candidates of a
// call of a closure use it).
type ClosureIndex struct {
	at   map[closureAt][]*Func
	byID map[FuncID]bool
}

type closureAt struct {
	file      string
	line, col int
}

// NewClosureIndex indexes the closures among the functions.
func NewClosureIndex(funcs []*Func) *ClosureIndex {
	ix := &ClosureIndex{at: map[closureAt][]*Func{}, byID: map[FuncID]bool{}}
	for _, f := range funcs {
		if f == nil || !IsClosureID(string(f.ID)) {
			continue
		}
		ix.byID[f.ID] = true
		file := f.Pos.File
		if file == "" {
			file = f.File
		}
		k := closureAt{file, f.Pos.Line, f.Pos.Col}
		ix.at[k] = append(ix.at[k], f)
	}
	return ix
}

// NewClosureIndexOf is NewClosureIndex over the functions of a Source: only the closures are read.
func NewClosureIndexOf(src Source) *ClosureIndex {
	ix := &ClosureIndex{at: map[closureAt][]*Func{}, byID: map[FuncID]bool{}}
	for i, n := 0, src.Len(); i < n; i++ {
		h := src.Head(i)
		if h.Gone || !IsClosureID(string(h.ID)) {
			continue
		}
		ix.byID[h.ID] = true
		f := Must(src, Ref{ID: h.ID, Seq: i})
		file := f.Pos.File
		if file == "" {
			file = f.File
		}
		k := closureAt{file, f.Pos.Line, f.Pos.Col}
		ix.at[k] = append(ix.at[k], f)
	}
	return ix
}

// Lookup is the functions of the closures whose environment has this type: n is how many functions are at the place that the type
// names (0 if the type is not one of an environment, or the program has none there), and f is the function when n is 1, else nil.
// A macro that writes the closure in many places makes many functions at one place (n >= 2), which the type cannot tell apart.
func (ix *ClosureIndex) Lookup(env string) (f *Func, n int) {
	m := envType.FindStringSubmatch(env)
	if m == nil {
		return nil, 0
	}
	line, _ := strconv.Atoi(m[2])
	col, _ := strconv.Atoi(m[3])
	fs := ix.at[closureAt{m[1], line, col}]
	if len(fs) == 1 {
		return fs[0], 1
	}
	return nil, len(fs)
}

// FuncOf is the ID of the function of the closure that an alloc of an environment is the value of: the function that the alloc
// says (Instr.Func: the extractor writes the ID of the closure there), if the program has it; else the one at the place that the
// type names (Lookup). "" if neither. This is the one entry that says which function an alloc of an environment is the value of.
// The type names a place, and a macro that writes a closure many times at one place makes many functions there, which the type
// cannot tell apart; the ID can. An alloc that has no ID (an old extractor, or a closure whose body is not read) is told by its type.
// A nil index cannot say whether the program has the function: the ID is taken as it is (as the Func of a make_closure is), and an
// alloc that has none is not told by its type.
func (ix *ClosureIndex) FuncOf(env string, fn FuncID) FuncID {
	if fn != "" && (ix == nil || ix.byID[fn]) {
		return fn
	}
	if ix == nil {
		return ""
	}
	if f, _ := ix.Lookup(env); f != nil {
		return f.ID
	}
	return ""
}

// IsMethodWrapper reports whether the function of the ID is one that go/ssa makes for a method value or a method
// expression. It has the symbol and blocks of a function, and is not the body of the method: it calls the method.
func IsMethodWrapper(id FuncID) bool {
	return strings.HasSuffix(string(id), "$bound") || strings.HasSuffix(string(id), "$thunk")
}
