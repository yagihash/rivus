package sites

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
	"github.com/yagihash/rivus/internal/model"
)

// A URL whose constant beginning already names the host (ssrf and open_redirect only): `"https://api.example.com/users/" + name`
// sends the request to api.example.com whatever name is, so the call is not a sink of either category. It is read from the
// values of one function, before the analysis of the flow of data, and only from what the languages promise about strings:
//
//   - the constant text before the first other part (a concatenation, an interpolation, the format of fmt.Sprintf up to its
//     first verb) is `scheme://host` followed by `/`, `?` or `#`. The scheme is http, https, ws or wss: in others (grpc's
//     `dns://server/name`, a database URL with `?host=`) what comes after the authority can still name the destination;
//   - a value made by Uri.parse or Uri.tryParse (Dart) from such a string, given no range, is the same URL;
//   - a variable assigned on several paths is one only when each path gives such a value.
//
// Where it does not hold, the sink stays: no `/`, `?` or `#` after the host (`"https://host" + x` lets x be `.evil.com` or
// `@evil.com`), a tainted part inside the authority, no scheme, a beginning that is not a constant (a parameter, a field, a Go
// variable of a package, a Dart one that is assigned again, the result of another call, a conversion from []byte or
// []rune), and a URL built in another function than the call. It says nothing about other
// dangers on the same host (`../` rewriting the path, a query parameter the server follows): those are not ssrf.
//
// The same reading says of a URL that net/url or net/http makes from such a string (Go) that its Host and Scheme hold
// nothing of the rest of the string, for the sinks that read those fields of the URL (fixedurl.go).

// fixedHostDepth bounds the walk over the definitions of a value (a loop can prepend to itself without end).
const fixedHostDepth = 32

type fixedHostWalk struct {
	env  *entryEnv
	form *irssa.Form
	seen map[fixedHostAt]bool // being walked or walked and found to hold: a cycle adds no other beginning
}

type fixedHostAt struct {
	ref    irssa.Ref
	before string
}

// fixedHostHolds reports whether every argument that the sink reads is a URL whose host the constant beginning fixes (or a
// constant, at least one not being one), for a sink of ssrf or open_redirect. A sink that names elements of the variadic
// arguments is never taken away: the elements are not read here.
func (e *entryEnv) fixedHostHolds(fn *ir.Func, in ir.Instr, at *IRRef, off int, s model.Sink) bool {
	if !fixedHostCategory(s.Category) || !fixedHostLang(ir.LangOf(fn.ID)) || s.WholeRecv() || s.HasParts() || len(s.Varargs.Index) > 0 || at == nil {
		return false
	}
	args := SinkArgs([]model.Sink{s}, len(in.Args)-off)
	if len(args) == 0 {
		return false
	}
	// in may be a view of the instruction (a call of a function value, or of a function that a call is given): the operands
	// are looked up by the local in the instruction itself
	real := fn.Blocks[at.Block].Instrs[at.Instr]
	var form *irssa.Form
	fixed := false
	for _, a := range args {
		if a+off >= len(in.Args) {
			return false
		}
		k := -1
		for i, l := range real.Args {
			if l == in.Args[a+off] {
				k = i
				break
			}
		}
		if k < 0 {
			return false
		}
		if form == nil {
			if form = e.formOf(fn); form == nil {
				return false
			}
		}
		ref := form.Operand(at.Block, at.Instr, k)
		w := &fixedHostWalk{env: e, form: form, seen: map[fixedHostAt]bool{}}
		if _, constant := w.text(ref, 0); constant {
			continue
		}
		if !w.holds(ref, "", 0) {
			return false
		}
		fixed = true
	}
	return fixed
}

func fixedHostCategory(c string) bool { return c == "ssrf" || c == "open_redirect" }

func fixedHostLang(l ir.Lang) bool { return l == ir.LangGo || l == ir.LangDart }

// formOf is the SSA form of the function, kept for the last one asked about.
func (e *entryEnv) formOf(fn *ir.Func) *irssa.Form {
	if e.lastForm == nil || e.lastForm.Func != fn {
		form, err := irssa.Build(fn)
		if err != nil {
			return nil
		}
		e.lastForm = form
	}
	return e.lastForm
}

// holds reports whether the string at ref, written after before, has its host fixed by a constant beginning.
func (w *fixedHostWalk) holds(ref irssa.Ref, before string, depth int) bool {
	if fixesHost(before) {
		return true
	}
	if depth > fixedHostDepth {
		return false
	}
	key := fixedHostAt{ref, before}
	if w.seen[key] {
		return true
	}
	switch ref.Kind {
	case irssa.RefPhi:
		w.seen[key] = true
		for _, p := range w.form.Phis[ref.Block] {
			if p.Var != ref.Var {
				continue
			}
			for _, a := range p.Args {
				if !w.holds(a, before, depth+1) {
					return false
				}
			}
			return true
		}
		return false
	case irssa.RefInstr:
	default:
		return false
	}
	in := w.form.Func.Blocks[ref.Block].Instrs[ref.Index]
	operand := func(k int) irssa.Ref { return w.form.Operand(ref.Block, ref.Index, k) }
	switch in.Op {
	case ir.OpConst, ir.OpGlobalLoad:
		s, ok := w.text(ref, depth)
		return ok && fixesHost(before+s)
	case ir.OpCopy, ir.OpConvert:
		if !w.sameText(in) {
			return false
		}
		return w.holds(operand(0), before, depth+1)
	case ir.OpBinop:
		if in.Operator != "+" || len(in.Args) != 2 {
			return false
		}
		if w.holds(operand(0), before, depth+1) {
			return true
		}
		left, ok := w.text(operand(0), 0)
		return ok && w.holds(operand(1), before+left, depth+1)
	case ir.OpCall:
		if in.Callee.Kind != ir.CalleeStatic || in.Callee.Recv || len(in.Args) == 0 {
			return false
		}
		switch in.Callee.Symbol {
		case "fmt.Sprintf":
			format, ok := w.text(operand(0), 0)
			return ok && fixesHost(before+formatPrefix(format))
		case "dart:core#Uri.parse", "dart:core#Uri.tryParse":
			// with a start or an end (not the nil of an omitted one), the URL is a part of the string
			for k := 1; k < len(in.Args); k++ {
				if !w.isNil(operand(k)) {
					return false
				}
			}
			return w.holds(operand(0), before, depth+1)
		}
	}
	return false
}

// sameText reports whether the result of a copy or a conversion holds the text of its operand. A conversion is followed
// only from a string: a []byte or a []rune can be written in place after its constant was converted to it.
func (w *fixedHostWalk) sameText(in ir.Instr) bool {
	if in.View || len(in.Args) != 1 {
		return false
	}
	if in.Op != ir.OpConvert {
		return true
	}
	a := int(in.Args[0])
	return a >= 0 && a < len(w.form.Func.Locals) && w.form.Func.Locals[a].Class == ir.ClassString
}

func stringConst(in ir.Instr) (string, bool) {
	c := in.Const
	if c == nil || c.Kind != ir.ConstString || c.Truncated {
		return "", false
	}
	return c.Value, true
}

func (w *fixedHostWalk) isNil(ref irssa.Ref) bool {
	if ref.Kind != irssa.RefInstr {
		return false
	}
	in := w.form.Func.Blocks[ref.Block].Instrs[ref.Index]
	return in.Op == ir.OpConst && in.Const != nil && in.Const.Kind == ir.ConstNil
}

// text is the string that ref holds when it is a constant, a concatenation of constants, or (Dart) a top-level variable
// that only its initializer assigns, to a constant. A Go variable is not read: it can be written through its address (a
// flag), and the constants of Go are already constants here.
func (w *fixedHostWalk) text(ref irssa.Ref, depth int) (string, bool) {
	if ref.Kind != irssa.RefInstr || depth > fixedHostDepth {
		return "", false
	}
	in := w.form.Func.Blocks[ref.Block].Instrs[ref.Index]
	operand := func(k int) irssa.Ref { return w.form.Operand(ref.Block, ref.Index, k) }
	switch in.Op {
	case ir.OpConst:
		return stringConst(in)
	case ir.OpGlobalLoad:
		if ir.LangOf(w.form.Func.ID) != ir.LangDart {
			return "", false
		}
		return w.env.globalString(in.Global)
	case ir.OpCopy, ir.OpConvert:
		if !w.sameText(in) {
			return "", false
		}
		return w.text(operand(0), depth+1)
	case ir.OpBinop:
		if in.Operator != "+" || len(in.Args) != 2 {
			return "", false
		}
		l, lok := w.text(operand(0), depth+1)
		r, rok := w.text(operand(1), depth+1)
		return l + r, lok && rok
	}
	return "", false
}

// formatPrefix is the text that a format of fmt writes before its first verb ("%%" is a percent sign).
func formatPrefix(format string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(format, '%')
		if i < 0 {
			b.WriteString(format)
			return b.String()
		}
		b.WriteString(format[:i])
		if !strings.HasPrefix(format[i:], "%%") {
			return b.String()
		}
		b.WriteByte('%')
		format = format[i+2:]
	}
}

// fixesHost reports whether a URL that begins with s has its host decided by s: `scheme://` of a web scheme, a host that
// is not empty, and the `/`, `?` or `#` that ends the authority. A backslash, which web URL parsers may read as `/`, or a
// space or a control character in the authority is not read.
func fixesHost(s string) bool {
	scheme, rest, ok := strings.Cut(s, "://")
	if !ok {
		return false
	}
	switch strings.ToLower(scheme) {
	case "http", "https", "ws", "wss":
	default:
		return false
	}
	end := strings.IndexAny(rest, "/?#")
	if end < 0 {
		return false
	}
	authority := rest[:end]
	if strings.IndexFunc(authority, func(r rune) bool { return r == '\\' || r <= ' ' || r == 0x7f }) >= 0 {
		return false
	}
	host := authority[strings.LastIndexByte(authority, '@')+1:]
	return host != "" && !strings.HasPrefix(host, ":")
}
