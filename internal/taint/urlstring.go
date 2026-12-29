package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// The text of a net/url.URL (String) keeps the host of the URL apart from the rest: what comes from the path, the query
// or the fragment (urlParts) cannot name the destination of a request, so it takes the check `url.host_fixed` there,
// which the rules that are about destinations hide on. It is a check and not a cut: every other rule reports the value
// as before. What comes from the scheme, the user, the host or the opaque part (urlHostParts) takes no check, and so does
// a URL that is tainted as a whole, which is read for both. A URL that this function made with no Host is left as the
// model says, since its path can then be the host (hostlessURL).

// urlHostParts are the fields of a net/url.URL that decide where a request goes.
var urlHostParts = []string{"Scheme", "Opaque", "User", "Host"}

// applyURLString applies the flows of the model of (*net/url.URL).String, and reports whether it did: with no rule that hides on the check, or a URL that may have no host, they are applied as written.
func (s *state) applyURLString(cc *callCtx, flows []model.Flow, mref *ModelRef) bool {
	check := s.eng.rules.URLPartsCheck
	if check == nil || len(*check.Neutralises) == 0 || cc.sym != "(*net/url.URL).String" || s.hostlessURL(cc) {
		return false
	}
	var host, rest, other []model.Flow
	for _, fl := range flows {
		if fl.From != "recv" || !fl.Standard {
			other = append(other, fl)
			continue
		}
		for _, f := range urlHostParts {
			p := fl
			p.From = "recv." + f
			host = append(host, p)
		}
		for _, f := range urlParts {
			p := fl
			p.From = "recv." + f
			rest = append(rest, p)
		}
	}
	if len(rest) == 0 {
		return false
	}
	o := opOf(*check)
	s.applyFlows(cc, append(host, other...), nil, "", mref)
	s.applyFlows(cc, rest, &o, "propagated by "+cc.sym, mref)
	return true
}

// hostlessURL reports whether the URL of the call may be one that this function made (a composite literal, new or a zero
// value) and gave no Host before the call (an empty string, or an assignment on only some ways to it, is none): with an empty host the path of such a URL can name the destination (`Scheme: "http"` and the path
// "evil.com/x" make "http://evil.com/x"). A URL that comes from elsewhere (url.Parse, a parameter, a field) is not one. A
// call that is not of the method itself (through a function value or an interface) is taken as one.
func (s *state) hostlessURL(cc *callCtx) bool {
	in := cc.in
	if in.Callee == nil || in.Callee.Symbol != cc.sym || in.Callee.Kind != ir.CalleeStatic || len(in.Args) == 0 {
		return true
	}
	w := &hostlessWalk{fn: s.fn, call: in, seen: map[*sg.Value]bool{}}
	return w.hostless(in.Args[0])
}

type hostlessWalk struct {
	fn   *sg.Func
	call *sg.Instr // the call of String
	seen map[*sg.Value]bool
}

func (w *hostlessWalk) hostless(v *sg.Value) bool {
	if w.seen[v] || v.Instr == nil {
		return false
	}
	w.seen[v] = true
	in := v.Instr
	switch in.Op {
	case sg.OpPhi:
		return slices.ContainsFunc(in.Args, w.hostless)
	case ir.OpCopy, ir.OpConvert, ir.OpLoad:
		// a load is of a variable that was not made a value (a closure captures it), or of the whole URL (`*p`)
		return len(in.Args) == 1 && w.hostless(in.Args[0])
	case ir.OpAlloc:
		if v.Type != "*net/url.URL" {
			return slices.ContainsFunc(w.stored(v), w.hostless) // a variable that holds a pointer to a URL
		}
		// as this function made it: no whole value is stored in it, or one that is itself hostless (`u := url.URL{…}` is a copy
		// of a literal)
		whole := w.stored(v)
		return !w.assignsHost(v) && (len(whole) == 0 || slices.ContainsFunc(whole, w.hostless))
	}
	return false
}

// stored are the values that the function stores at v.
func (w *hostlessWalk) stored(v *sg.Value) []*sg.Value {
	var out []*sg.Value
	for _, b := range w.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpStore && len(in.Args) == 2 && in.Args[0] == v {
				out = append(out, in.Args[1])
			}
		}
	}
	return out
}

// assignsHost reports whether the function gives the URL that alloc made a Host on every way to the call: a value stored
// where the URL is made (the block of the alloc, where a composite literal stores its fields) or where every way to the call
// passes. A function that also stores the empty string there gives none: the order of the two is not followed.
func (w *hostlessWalk) assignsHost(alloc *sg.Value) bool {
	assigned := false
	for _, b := range w.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpFieldStore || in.IR == nil || in.IR.Field != "Host" || len(in.Args) != 2 || in.Args[0] != alloc {
				continue
			}
			if emptyString(in.Args[1]) {
				return false
			}
			if b == w.call.Block && in.Index > w.call.Index {
				continue
			}
			if b == alloc.Instr.Block || b.Dominates(w.call.Block) {
				assigned = true
			}
		}
	}
	return assigned
}

// emptyString reports whether v is the literal "" (or the zero value of a string).
func emptyString(v *sg.Value) bool {
	return v.Kind == sg.KConst && (v.Const == nil || v.Const.Kind == ir.ConstString && v.Const.Value == "")
}
