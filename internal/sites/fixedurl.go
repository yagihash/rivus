package sites

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
)

// The calls of the standard library that make a URL from a string. Where the constant beginning of the string fixes the host
// (fixedhost.go), the host and the scheme of the URL hold nothing of the rest of the string: a flow of the taint analysis
// writes it to the path, the query and the fragment only. It is what a sink that reads `URL.Host` sees; a sink that reads the
// whole URL sees it as before.

// URLMaker is where such a call has the string and the URL.
type URLMaker struct {
	Arg int // the argument with the string, the receiver not counted
	// Field is the field of the first result that holds the URL, "" when the result is the URL itself. A result that has one
	// has a field Host too, which holds the host of the URL.
	Field string
}

var urlMakers = map[string]URLMaker{
	"net/url.Parse":                  {},
	"net/url.ParseRequestURI":        {},
	"(*net/url.URL).Parse":           {},
	"net/http.NewRequest":            {Arg: 1, Field: "URL"},
	"net/http.NewRequestWithContext": {Arg: 2, Field: "URL"},
}

// FixedURL is a call that makes a URL whose host is fixed.
type FixedURL struct {
	Symbol string
	URLMaker
}

// noteFixedURL records the call at the instruction if it makes a URL whose host the constant beginning of the string fixes.
func (e *entryEnv) noteFixedURL(res *Result, fn *ir.Func, at IRInstr, in ir.Instr) {
	if in.Callee.Kind != ir.CalleeStatic {
		return
	}
	m, ok := urlMakers[in.Callee.Symbol]
	if !ok {
		return
	}
	k := m.Arg
	if in.Callee.Recv {
		k++
	}
	if k >= len(in.Args) {
		return
	}
	form := e.formOf(fn)
	if form == nil || !fixedHostString(e, form, form.Operand(at.Block, at.Instr, k)) {
		return
	}
	if res.FixedURLs == nil {
		res.FixedURLs = map[IRInstr]FixedURL{}
	}
	res.FixedURLs[at] = FixedURL{Symbol: in.Callee.Symbol, URLMaker: m}
}

func fixedHostString(e *entryEnv, form *irssa.Form, ref irssa.Ref) bool {
	w := &fixedHostWalk{env: e, form: form, seen: map[fixedHostAt]bool{}}
	return w.holds(ref, "", 0)
}
