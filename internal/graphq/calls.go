package graphq

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/yagihash/rivus/internal/graphdb"
)

// CallsSchema is the name of a line of "rivus graph calls".
const CallsSchema = "rivus.calls/1"

// The reasons a call has no callee ("unresolved" of a line).
const (
	// UnresolvedNoCandidates: a call through an interface, or a call by name, that has no function to reach (no implementation was
	// seen, or the function has no body and no model). Not a call of a function value that rivus did not follow: that is
	// UnresolvedImplicitCallee.
	UnresolvedNoCandidates = "no_candidates"
	// UnresolvedImplicitCallee: the function without a body that the call names (of the standard library) calls code in its own
	// body, on what it is given (a method of an operand, a function value), and the call graph does not know which; or a call of a
	// function value that no function is known for (it was not followed). A line of the call that has an edge says the ones that are
	// known (Implicit, Context); this line says that there may be more.
	UnresolvedImplicitCallee = "implicit_callee_unknown"
)

// CallLine is a line of "rivus graph calls": a call and one function it may reach, or (with Unresolved) a call that reaches
// none that rivus knows. Positions are "file:line:col" with the line and the column counted from 1, the file as the
// graph has it (relative to the analysed directory).
type CallLine struct {
	Schema string `json:"schema"`
	// Site is where the call is ("" for a call that the builder adds and that has no place in the source).
	Site   string `json:"site,omitempty"`
	Caller string `json:"caller"`
	// Kind is how the call is written: static, interface (a method on a receiver), value (the candidates of the last two are the
	// callees), or builtin. Not how far it was resolved: that is Candidates.
	Kind string `json:"kind"`
	// Candidates is how many functions the call may reach (the lines of a call all say the same number).
	Candidates int `json:"candidates"`
	// Name is what the call names, for a call that no function says (the interface method, the builtin).
	Name   string  `json:"name,omitempty"`
	Callee *Callee `json:"callee,omitempty"`
	// Unresolved is why there is no callee. A builtin is not unresolved: it has no function to reach.
	Unresolved string `json:"unresolved,omitempty"`
	// Implicit is set on the line of a callee that the call does not write: the function without a body that the call names calls it in its
	// own code (fmt calls String). The call has the line of that function too.
	Implicit bool `json:"implicit,omitempty"`
	// Context is set on the line of a callee that only some callers' arguments give: "rivus analyze" followed the call of a function value
	// to it when a caller passed it (a function handed to a helper that calls it). The call's own candidates do not have it; the call
	// may reach it, in that context.
	Context bool `json:"context,omitempty"`
	// MadeAt are where the closures are made ("file:line:col") that "rivus analyze" followed this call to the callee with: the call
	// applied the closure made there. Not every call that reaches a closure has it (a closure applied where it is made, or by a
	// model, has no call), and the graph written without the analysis never does.
	MadeAt []string `json:"made_at,omitempty"`
}

// Callee is a function that a call may reach.
type Callee struct {
	ID     string `json:"id"`
	Symbol string `json:"symbol"`
	// Decl is where it is declared ("file:line:col"), empty for a function without a body or a position.
	Decl    string `json:"decl,omitempty"`
	HasBody bool   `json:"has_body"`
}

func posOf(file string, line, col int) string {
	if file == "" || line == 0 {
		return ""
	}
	return fmt.Sprintf("%s:%d:%d", file, line, col)
}

// Calls writes every call edge of the graph to w, a line (JSON) for each, in a fixed order, and returns how many lines it wrote.
func Calls(db *graphdb.DB, w io.Writer, deps bool) (int, error) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	n := 0
	err := db.WalkCalls(deps, func(e graphdb.CallEdge) error {
		l := CallLine{Schema: CallsSchema, Site: posOf(e.File, e.Line, e.Col), Caller: e.Caller, Kind: e.Kind, Candidates: e.NCand, Name: e.Callee, Implicit: e.Implicit, Context: e.Context, MadeAt: e.MadeAt}
		if e.ImplicitUnknown {
			l.Unresolved = UnresolvedImplicitCallee
		} else if e.ToFID != "" {
			l.Callee = &Callee{ID: e.ToFID, Symbol: e.ToSymbol, Decl: posOf(e.ToFile, e.ToLine, e.ToCol), HasBody: e.ToHasBody}
		} else if e.Kind != graphdb.KindBuiltin {
			l.Unresolved = UnresolvedNoCandidates
		}
		n++
		return enc.Encode(l)
	})
	return n, err
}
