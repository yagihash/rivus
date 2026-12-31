package taint

import (
	"slices"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// An http.Client calls the RoundTrip of what its Transport holds. When that is a type of the program, the value goes
// into code that rivus reads but does not follow it to: the model of a method of the client says what comes out of the
// call, and a row of `calls` can call an argument or the receiver only, not a method of what a field of the receiver
// holds. So the call is noted. Which Transport a client has is not told, so any RoundTripper of the program counts.

// clientSends is how many of the last operands of a method of http.Client are what it is given to send (the receiver
// comes before them, where it is among the operands).
var clientSends = map[string]int{
	"(*net/http.Client).Do":       1,
	"(*net/http.Client).Get":      1,
	"(*net/http.Client).Head":     1,
	"(*net/http.Client).Post":     3,
	"(*net/http.Client).PostForm": 2,
}

// maxNamedRoundTrippers is how many RoundTrip methods the note names; the others are counted.
const maxNamedRoundTrippers = 3

// noteOwnRoundTripper notes a call of http.Client that sends something that is not a constant in a program that has a
// RoundTripper of its own.
func (s *state) noteOwnRoundTripper(cc *callCtx) {
	n := clientSends[cc.sym]
	if n == 0 {
		return
	}
	sent := cc.args[max(len(cc.args)-n, 0):]
	if !slices.ContainsFunc(sent, func(v *sg.Value) bool { return v != nil && v.Kind != sg.KConst }) {
		return
	}
	if detail := s.eng.ownRoundTrippers(); detail != "" {
		s.newNote(cc.in, KindUnsupported, detail, cc.sym)
	}
}

// ownRoundTrippers is the detail of the note, or "" when the code of the project (not its dependencies) declares no
// method with the signature of http.RoundTripper.
func (e *Engine) ownRoundTrippers() string {
	e.roundTripOnce.Do(func() {
		var names []string
		canon := e.prog.IR.CanonType() // a signature may be written with aliases
		for _, fn := range e.prog.Funcs {
			if isOwnRoundTrip(canon, fn) {
				names = append(names, fn.Symbol)
			}
		}
		if len(names) == 0 {
			return
		}
		slices.Sort(names)
		more := ""
		if len(names) > maxNamedRoundTrippers {
			more = " and " + strconv.Itoa(len(names)-maxNamedRoundTrippers) + " more"
			names = names[:maxNamedRoundTrippers]
		}
		e.roundTripDetail = "the program has its own http.RoundTripper (" + strings.Join(names, ", ") + more +
			"): if it is the Transport of this client, the client calls it with the request, and what it does with the value there is not followed"
	})
	return e.roundTripDetail
}

// isOwnRoundTrip says that fn is a method `RoundTrip(*http.Request) (*http.Response, error)` written in the project. A
// wrapper that the compiler makes (for a method that a type has by embedding, or a pointer's of a value method) is not
// Dep and has the symbol of the method it wraps, which may be a dependency's: it has no source (ir.Func.End), and the
// method that was written is counted where it is.
func isOwnRoundTrip(canon ir.TypeCanon, fn *sg.Func) bool {
	return !fn.Dep && fn.IR.End.Line > 0 && fn.Recv && strings.HasSuffix(fn.Symbol, ").RoundTrip") &&
		len(fn.Params) == 2 && canon.Canon(string(fn.Params[1].Type)) == "*net/http.Request" &&
		slices.EqualFunc(fn.IR.Results, []string{"*net/http.Response", "error"}, func(t ir.TypeID, want string) bool {
			return canon.Canon(string(t)) == want
		})
}
