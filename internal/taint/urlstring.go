package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// The text of a net/url.URL (String) keeps the host of the URL apart from the rest: what comes from the path, the query
// or the fragment (urlParts) cannot name the destination of a request, so it takes the check `url.host_fixed` there,
// which the rules that are about destinations hide on. It is a check and not a cut: every other rule reports the value
// as before. What comes from the scheme, the user, the host or the opaque part (urlHostParts) takes no check, and so does
// a URL that is tainted as a whole, which is read for both. A URL that this function made with no Host is left as the
// model says, since its path can then be the host (hostlessURL). The check says that the text begins with that host, and a
// part cut from the text need not: it is taken only where every use of the result is seen to keep the beginning up to a sink
// that hides on it (keptToSink).

// urlHostParts are the fields of a net/url.URL that decide where a request goes.
var urlHostParts = []string{"Scheme", "Opaque", "User", "Host"}

// applyURLString applies the flows of the model of (*net/url.URL).String, and reports whether it did: with no rule that
// hides on the check, a URL that may have no host, or a result that may be cut, they are applied as written.
func (s *state) applyURLString(cc *callCtx, flows []model.Flow, mref *ModelRef) bool {
	check := s.eng.rules.URLPartsCheck
	if check == nil || len(*check.Neutralises) == 0 || cc.sym != "(*net/url.URL).String" || s.hostlessURL(cc) ||
		len(cc.in.Dsts) == 0 || !s.keptToSink(cc.in.Dsts[0], *check.Neutralises, map[*sg.Value]bool{}) {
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

// keptToSink reports whether every use of the text v in the function keeps its beginning and ends at an argument that a sink
// of one of the categories reads: the text itself (a copy, a conversion, a merge) or with more added after it. Any other use
// (a slice, a call that is not such a sink, a store, a return) may cut the text or give it to code that does.
func (s *state) keptToSink(v *sg.Value, categories []string, seen map[*sg.Value]bool) bool {
	if seen[v] {
		return true
	}
	seen[v] = true
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if !slices.Contains(in.Args, v) {
				continue
			}
			switch {
			case in.Op == ir.OpCall:
				if !s.readBySink(in, v, categories) {
					return false
				}
				continue
			case in.Op == sg.OpPhi || in.Op == ir.OpConvert:
			case in.Op == ir.OpCopy && (in.IR == nil || !in.IR.View): // a View is a slice of the text
			case in.Op == ir.OpBinop && in.IR != nil && in.IR.Operator == "+" && in.Args[0] == v && in.Args[1] != v:
			default:
				return false
			}
			for _, d := range in.Dsts {
				if !s.keptToSink(d, categories, seen) {
					return false
				}
			}
		}
	}
	return true
}

// readBySink reports whether the call reads v only at arguments of sinks of the categories. A call of a function value or
// through an interface is not read.
func (s *state) readBySink(in *sg.Instr, v *sg.Value, categories []string) bool {
	if in.Callee == nil || in.Callee.Kind != ir.CalleeStatic {
		return false
	}
	var sinks []model.Sink
	for _, k := range s.eng.rules.Sinks[in.Callee.Symbol] {
		if slices.Contains(categories, k.Category) {
			sinks = append(sinks, k)
		}
	}
	shape := sites.CallShape{N: len(in.Args), HasRecv: in.Recv() != nil}
	read := sites.SinkArgOperands(sinks, shape)
	for i, a := range in.Args {
		if a == v && !slices.Contains(read, i) {
			return false
		}
	}
	return true
}

// hostlessURL reports whether the URL of the call may have no Host: with an empty host the path of a URL can name the
// destination (`Scheme: "http"` and the path "evil.com/x" make "http://evil.com/x"). Only a URL that is seen to have one is
// not taken as such (hasHost), and none is in a function that writes a URL without a Host where it may be read again
// (putsHostless). A call that is not of the method itself (through a function value or an interface) is.
func (s *state) hostlessURL(cc *callCtx) bool {
	in := cc.in
	if in.Callee == nil || in.Callee.Symbol != cc.sym || in.Callee.Kind != ir.CalleeStatic || len(in.Args) == 0 {
		return true
	}
	w := &hostWalk{fn: s.fn, call: in, memo: map[hostAt]bool{}}
	return w.putsHostless() || !w.hasHost(in.Args[0], in)
}

type hostWalk struct {
	fn   *sg.Func
	call *sg.Instr // the call of String
	// memo is the answer for a value read at an instruction; true while it is walked, since a cycle adds no other URL
	memo map[hostAt]bool
}

type hostAt struct {
	v  *sg.Value
	at *sg.Instr
}

// hasHost reports whether v, a URL or what one is read through, is seen to have a Host where it is read (at: the call of
// String, or the load that copied the URL before it): it is made
// elsewhere (the result of a call, a parameter, a captured or package variable, or what is read through one of these), or
// this function makes it and gives it one on every way there (given). Anything else is not seen to have one.
func (w *hostWalk) hasHost(v *sg.Value, at *sg.Instr) bool {
	k := hostAt{v, at}
	if out, ok := w.memo[k]; ok {
		return out
	}
	w.memo[k] = true
	out := w.walk(v, at)
	w.memo[k] = out
	return out
}

func (w *hostWalk) walk(v *sg.Value, at *sg.Instr) bool {
	switch v.Kind {
	case sg.KParam, sg.KFreeVar, sg.KGlobal:
		return true
	case sg.KConst:
		return v.Type == "*net/url.URL" // nil is no URL; the zero value of a URL has no Host
	}
	if v.Instr == nil {
		return false
	}
	in := v.Instr
	all := func(args []*sg.Value) bool {
		return len(args) > 0 && !slices.ContainsFunc(args, func(a *sg.Value) bool { return !w.hasHost(a, at) })
	}
	switch in.Op {
	case ir.OpCall:
		return !standsForRead(in) || all(in.Args)
	case sg.OpPhi:
		return all(in.Args)
	case ir.OpLoad:
		if v.Type == "net/url.URL" {
			at = in // a copy of the URL: what it has is what the URL had then
		}
		return len(in.Args) > 0 && w.hasHost(in.Args[0], at)
	case ir.OpCopy, ir.OpConvert, ir.OpTypeAssert, ir.OpUnop, ir.OpAddrOf, ir.OpFieldLoad, ir.OpIndexLoad:
		return len(in.Args) > 0 && w.hasHost(in.Args[0], at)
	case ir.OpGlobalLoad:
		return true
	case ir.OpAlloc:
		switch v.Type {
		case "*net/url.URL":
			return w.given(v, at)
		case "**net/url.URL": // a variable that holds a pointer to a URL (a closure captures it)
			stores := w.stores(v)
			return len(stores) > 0 && !slices.ContainsFunc(stores, func(st *sg.Instr) bool { return !w.hasHost(st.Args[1], at) })
		}
	}
	return false
}

// standsForRead reports whether the call is not of a function but stands for reading what its operands hold (a receive
// from a channel, a range over a map or a channel).
func standsForRead(in *sg.Instr) bool {
	if in.Callee == nil || in.Callee.Kind != ir.CalleeStatic {
		return false
	}
	switch in.Callee.Symbol {
	case symChanRecv, symRangeStart, symRangeNext, symRangeNextS:
		return true
	}
	return false
}

// given reports whether the function gives the URL that alloc made a Host on every way to at: by a store of Host, or
// of a whole URL that has one, that every way passes, with no whole URL without one stored except before it. A function that
// also stores a Host that may be the empty string gives none: the order of the two is not followed.
func (w *hostWalk) given(alloc *sg.Value, at *sg.Instr) bool {
	var gives, takes []*sg.Instr
	for _, b := range w.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpFieldStore || in.IR == nil || in.IR.Field != "Host" || len(in.Args) != 2 || in.Args[0] != alloc {
				continue
			}
			if mayBeEmpty(in.Args[1], map[*sg.Value]bool{}) {
				return false
			}
			gives = append(gives, in)
		}
	}
	for _, st := range w.stores(alloc) {
		if w.hasHost(st.Args[1], at) {
			gives = append(gives, st)
		} else {
			takes = append(takes, st)
		}
	}
	return slices.ContainsFunc(gives, func(g *sg.Instr) bool {
		// every way to at passes g: it is where the URL is made (where a composite literal stores its fields) or in a
		// block that every way passes, and it is not after at
		if g.Block == at.Block && g.Index > at.Index || g.Block != alloc.Instr.Block && !g.Block.Dominates(at.Block) {
			return false
		}
		return !slices.ContainsFunc(takes, func(t *sg.Instr) bool { return !before(t, g) })
	})
}

// before reports whether every way to b passes a first.
func before(a, b *sg.Instr) bool {
	if a.Block == b.Block {
		return a.Index < b.Index
	}
	return a.Block.Dominates(b.Block)
}

// stores are the instructions of the function that store a whole value at v.
func (w *hostWalk) stores(v *sg.Value) []*sg.Instr {
	var out []*sg.Instr
	for _, b := range w.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpStore && len(in.Args) == 2 && in.Args[0] == v {
				out = append(out, in)
			}
		}
	}
	return out
}

// putsHostless reports whether the function writes a URL that is not seen to have a Host into a place that is not a URL or
// a variable of its own: a field, an element, a channel, a package variable, or what a pointer from elsewhere (or one of several)
// points at. What is read back from there looks as if it were made elsewhere, so no URL of the function is taken to have a
// Host then. The stores into a URL of its own are followed one by one (given).
func (w *hostWalk) putsHostless() bool {
	for _, b := range w.fn.Blocks {
		for _, in := range b.Instrs {
			switch in.Op {
			case ir.OpStore:
				if len(in.Args) != 2 || ownURLPlace(in.Args[0]) {
					continue
				}
			case ir.OpFieldStore, ir.OpIndexStore, ir.OpGlobalStore:
			case ir.OpCall:
				if in.Callee == nil || in.Callee.Symbol != symChanSend {
					continue
				}
			default:
				continue
			}
			if v := in.Args[len(in.Args)-1]; (v.Type == "net/url.URL" || v.Type == "*net/url.URL") && !w.hasHost(v, w.call) {
				return true
			}
		}
	}
	return false
}

// ownURLPlace reports whether v is a URL, or a variable of a pointer to one, that the function allocates.
func ownURLPlace(v *sg.Value) bool {
	return v.Instr != nil && v.Instr.Op == ir.OpAlloc && (v.Type == "*net/url.URL" || v.Type == "**net/url.URL")
}

// mayBeEmpty reports whether v may be the literal "" (or the zero value of a string).
func mayBeEmpty(v *sg.Value, seen map[*sg.Value]bool) bool {
	if seen[v] {
		return false
	}
	seen[v] = true
	if v.Kind == sg.KPhi {
		return slices.ContainsFunc(v.Instr.Args, func(a *sg.Value) bool { return mayBeEmpty(a, seen) })
	}
	return v.Kind == sg.KConst && (v.Const == nil || v.Const.Kind == ir.ConstString && v.Const.Value == "")
}
