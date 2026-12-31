package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The body of the Dart SDK is not read, so what a function of it puts in the exception it throws is not known: the value that
// `int.parse(v)` was given is in the `source` of its FormatException. No flow is made for it. A call in a try whose exception a
// handler reads has a note, unless a model says what the function puts in the exception (`to: throw`).

func sdkThrowDetail(symbol string) string {
	return "an exception thrown by " + symbol + " may carry what is passed to it, and a catch reads the exception: the body of the Dart SDK is not read, so what it puts in the exception is not followed (rivus' limit, not the code's)"
}

// callsSDK says whether the callee is a function of the SDK. The method `dart:core#dynamic.name` of a call on a `dynamic`
// receiver is not: its candidates are methods of the code, whose bodies are read. (`dynamic.invoke`, a static callee, is what
// stands for a receiver that may be a value of the SDK.)
func callsSDK(c *ir.Callee) bool {
	return strings.HasPrefix(c.Symbol, "dart:") && !(c.Kind == ir.CalleeDynamic && strings.HasPrefix(c.Symbol, "dart:core#dynamic."))
}

// throwCarriesNothing says whether no exception of the function of the SDK can hold what it is given.
func throwCarriesNothing(symbol string, args []*sg.Value) bool {
	switch symbol {
	case "dart:core#print", "dart:core#identical", "dart:core#identityHashCode",
		// what these throw says what state the receiver is in, not what they were given
		"dart:core#Iterable.contains", "dart:core#List.add", "dart:io#_StdSink.writeln":
		return true
	case "dart:convert#jsonEncode":
		// it throws for what has no JSON form, which a string, an int and a bool all have (a double may be NaN)
		return !slices.ContainsFunc(args, func(a *sg.Value) bool {
			return !sg.IsNull(a) && a.Type != "dart:core#String" && a.Type != "dart:core#int" && a.Type != "dart:core#bool"
		})
	}
	// int.tryParse and the like answer null for what they cannot read
	return strings.HasSuffix(symbol, ".tryParse")
}

// sdkThrowNotes notes the calls of the SDK, in a try, that are given what has taint and whose exception a handler reads.
func (s *state) sdkThrowNotes() {
	var uses map[*sg.Value][]*sg.Instr // made when the first handler is looked at
	read := map[*sg.Block]bool{}
	for _, b := range s.fn.Blocks {
		h := exceptionSucc(b)
		if h == nil {
			continue
		}
		in := lastCall(b)
		if in == nil || in.Callee == nil || !callsSDK(in.Callee) || throwCarriesNothing(in.Callee.Symbol, in.CallArgs()) ||
			s.eng.rules.SaysThrown(in.Callee.Symbol, s.eng.opts.NumericTaint) {
			continue
		}
		if len(s.flatten(valuesLocs(s, in.CallArgs()))) == 0 {
			continue
		}
		if uses == nil {
			uses = usesOf(s.fn)
		}
		r, ok := read[h]
		if !ok {
			r = readsException(h, uses, map[*sg.Block]bool{})
			read[h] = r
		}
		if r {
			s.newNote(in, KindUnsupported, sdkThrowDetail(in.Callee.Symbol), in.Callee.Symbol)
		}
	}
}

// exceptionSucc is where an exception of the block goes in its function, or nil.
func exceptionSucc(b *sg.Block) *sg.Block {
	for i, e := range b.Edges {
		if e.Kind == ir.EdgeException {
			return b.Succs[i]
		}
	}
	return nil
}

// lastCall is the last call of the block: the one whose exception the block's edge is for.
func lastCall(b *sg.Block) *sg.Instr {
	for _, in := range slices.Backward(b.Instrs) {
		if in.Op == ir.OpCall {
			return in
		}
	}
	return nil
}

// readsException says whether the handler that starts at h does something with the exception it takes, other than asking its
// type or throwing it again. An exception that is thrown again is followed to the handler that takes it next, in the same
// function; a caller's handler is not looked at.
func readsException(h *sg.Block, uses map[*sg.Value][]*sg.Instr, seen map[*sg.Block]bool) bool {
	if seen[h] {
		return false
	}
	seen[h] = true
	var work []*sg.Value
	for _, in := range h.Instrs {
		if in.Op == ir.OpExceptionValue {
			work = append(work, in.Dsts...)
		}
	}
	held := map[*sg.Value]bool{} // the values that are the exception
	for len(work) > 0 {
		v := work[len(work)-1]
		work = work[:len(work)-1]
		if held[v] {
			continue
		}
		held[v] = true
		for _, in := range uses[v] {
			switch {
			case in.Op == ir.OpCopy:
				work = append(work, in.Dsts...) // the variable of the catch clause
			case in.Op == ir.OpBinop && in.IR != nil && (in.IR.Operator == "is" || in.IR.Operator == "is!"):
			case in.Op == sg.OpThrow:
				if next := exceptionSucc(in.Block); next != nil && readsException(next, uses, seen) {
					return true
				}
			default:
				return true
			}
		}
	}
	return false
}
