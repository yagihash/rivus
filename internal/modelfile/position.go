package modelfile

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model"
)

// Position is a place of a call or of a callback, as a file writes it: `recv`, `argN`, `args`, `result`, `resultN`,
// `results`, `named.x`, `varargs`, `varargN`, `throw` (the `to` of a flow only, followed by one field at most), followed by steps (`.Field`, `.content`, `[k]`, `[]`, `[argN]`), or
// `argN...` (the argument N and every one after it), which takes no steps. A field whose
// name is one that the grammar reads otherwise (QuotedOnly) is written quoted: `arg0."value"`. There is one
// grammar for every section; which shapes a section takes is what slot says.
// The arguments of a model file of Rust count `self` as `arg0`, and `recv` is read there as another name of `arg0`,
// except in callbacks[].value_from[].at, which is about the callback. The analysis counts them so on a call through a
// trait too (sites.Arg0), also at a place of a function of Rust that a rule file names. In Go and Dart the receiver is
// `recv` and is not one of the `argN`.
type Position struct {
	Text  string // as written, but a leading `recv` that was read as arg0 (ReceiverAsArg0) is arg0 here
	Base  Base
	Index int      // of argN, argN..., resultN and varargN; -1 for the others
	Name  string   // of named.x
	Steps []string // quotes are kept only on a field that needs them (QuotedOnly)
}

// Base is what a position starts from.
type Base int

// The bases.
const (
	BaseRecv Base = iota
	BaseArg
	BaseArgs
	BaseResult
	BaseResults
	BaseNamed
	BaseVarargs
	BaseArgsFrom // argN...
	BaseValue    // what is assigned to a field (field_use.go); only a use of a `field:` row has it
	BaseThrow    // what the call throws; only the `to` of a flow has it
)

// slot is where a position is written.
type slot int

const (
	slotSourceAt     slot = iota // value_from[].at
	slotCheckAt                  // adds_check[].at, removes_check[].at
	slotUseAt                    // used_as[].at
	slotFrom                     // moves[].from
	slotTo                       // moves[].to
	slotFunctionAt               // callbacks[].function_at, and the positions of a fact that are one argument
	slotCallFunction             // calls[].function_at
	slotCallbackArg              // callbacks[].value_from[].at
	slotConditionOn              // of, on
	slotCallWith                 // calls[].with[]
	slotCallReturn               // calls[].return_to
	slotTypeOf                   // of of argument_type_is
)

// ReceiverAsArg0 writes a position that starts at the receiver as one that starts at arg0.
func ReceiverAsArg0(s string) string {
	if rest, ok := strings.CutPrefix(s, "recv"); ok && (rest == "" || rest[0] == '.' || rest[0] == '[') {
		return "arg0" + rest
	}
	return s
}

// parsePosition reads s for one slot. A shape that the grammar has and nothing implements yet is
// CodePositionUnimplemented, with the name of what it would do.
func parsePosition(s string, at slot) (Position, Code, string) {
	p, ok := splitPosition(s)
	if !ok {
		return p, CodePosition, "not a position: a position is recv, argN, args, result, resultN, results, named.x or varargs, then .Field, .content, [k], [] or [argN]"
	}
	if p.Base == BaseThrow {
		if at != slotTo {
			return p, CodePositionUnimplemented, "a value that an exception carries (`throw`) is followed only from the `to` of moves and numeric_moves"
		}
		if _, err := model.ParseDest(s); err != nil {
			return p, CodePosition, "what is thrown is written throw, or throw.name for one field of it"
		}
		return p, "", ""
	}
	for _, st := range p.Steps {
		switch {
		case st == ".yield" || strings.HasPrefix(st, ".yield["):
			return p, CodePositionUnimplemented, "the values that an iterator yields (`.yield`) are not followed yet"
		case st == ".return":
			return p, CodePositionUnimplemented, "what a callback returns (`argN.return`) cannot be named as a position yet"
		}
	}
	// only the lowering of callbacks reads a range of arguments: anywhere else it would be read as something else
	if p.Base == BaseArgsFrom && at != slotCallbackArg {
		return p, CodePosition, "a range of arguments (`argN...`) is read only in callbacks[].value_from[].at"
	}
	if p.Base == BaseNamed && at != slotUseAt && at != slotConditionOn && at != slotTypeOf {
		return p, CodePositionUnimplemented, "a named argument (`named.x`) can only be named by used_as and by a condition for now"
	}
	fields := false // a step that selects a field
	for _, st := range p.Steps {
		if isField(st) {
			fields = true
		}
	}
	bad := func(why string) (Position, Code, string) { return p, CodePosition, why }
	switch at {
	case slotUseAt:
		if p.Base == BaseResult || p.Base == BaseResults {
			return bad("a use is at what goes into the call, not at a result")
		}
		for _, st := range p.Steps {
			if !isField(st) && st != "[]" {
				return bad("a use takes a path of fields and [] only; a field named content, value or wrapped is written quoted, as in arg0.\"value\"")
			}
		}
	case slotSourceAt, slotCheckAt, slotCallbackArg:
		if fields {
			return p, CodePositionUnimplemented, "selecting a field here (`argN.Field`) is not implemented yet"
		}
		if at == slotCallbackArg && p.Base != BaseArg && p.Base != BaseArgs && p.Base != BaseArgsFrom {
			return bad("a value that a callback receives is at argN, argN... or args of the callback")
		}
		if at == slotSourceAt && len(p.Steps) > 0 {
			return bad("a source is at a whole position, without steps")
		}
		if at == slotCheckAt && !destination(s) {
			return bad("not a position that a check can be at")
		}
	case slotFrom:
		if fields && ((p.Base != BaseArg && p.Base != BaseRecv) || slices.ContainsFunc(p.Steps, func(st string) bool { return !isField(st) })) {
			return p, CodePositionUnimplemented, "a flow from a field is written as recv.Field or argN.Field, then more fields: no other step goes with it yet"
		}
		if !flowSource(p, s) {
			return bad("not a position that a flow can start from")
		}
	case slotTo:
		// model.ParseDest takes a last name that it cannot read as a field for a part, which would load and do nothing
		sel, err := model.ParseDest(s)
		if err != nil && !fields {
			return bad("not a position that a flow can go to")
		}
		if err != nil || (sel.Part != "" && isField("."+sel.Part)) {
			return p, CodePositionUnimplemented, "a flow into a field is written as recv.Field, argN.Field or resultN.Field, then more fields, or as result.0 or result.Some.0.1: no other step goes with it yet"
		}
	case slotFunctionAt:
		if fields {
			return p, CodePositionUnimplemented, "a function held in a field (`argN.Field`) cannot be called yet"
		}
		if p.Base != BaseArg || len(p.Steps) > 0 {
			return bad("the function of a callback is one argument: argN")
		}
	case slotCallFunction:
		// a method of a function type calls its receiver
		if fields {
			return p, CodePositionUnimplemented, "a function held in a field (`argN.Field`) cannot be called yet"
		}
		if (p.Base != BaseArg && p.Base != BaseRecv) || len(p.Steps) > 0 {
			return bad("the function that is called is the receiver or one argument: recv or argN")
		}
	case slotConditionOn:
		if (p.Base != BaseArg && p.Base != BaseRecv && p.Base != BaseNamed) || len(p.Steps) > 0 {
			return bad("a condition is about one argument (argN, named.x) or the receiver")
		}
	case slotTypeOf:
		one := p.Base == BaseArg || p.Base == BaseRecv || p.Base == BaseNamed || p.Base == BaseVarargs && p.Index >= 0
		if !one || len(p.Steps) > 0 {
			return bad("the condition on a type is about one argument (argN, varargN, named.x) or the receiver")
		}
	case slotCallWith:
		if _, err := model.ParseSource(s); err != nil || fields || (p.Base != BaseRecv && p.Base != BaseArg) {
			return bad("a called function is given argN or recv, or a cell of one (argN[])")
		}
	case slotCallReturn:
		if fields || !destination(s) || (p.Base != BaseRecv && p.Base != BaseArg && p.Base != BaseResult) {
			return bad("what a called function returns goes to result, resultN, argN or recv, or a cell of argN or recv")
		}
	}
	return p, "", ""
}

// The parts that the engine and the bundled rows give a meaning to (.content, .value, .wrapped) are not fields of the
// value; every other name after a dot is one.
func isField(step string) bool {
	switch step {
	case ".content", ".value", ".wrapped":
		return false
	}
	return strings.HasPrefix(step, ".")
}

// QuotedOnly says whether an unquoted `.name` in a path of fields (used_as[].at, moves[].from, moves[].to) means something
// else than the field of that name.
func QuotedOnly(name string) bool {
	switch name {
	case "content", "value", "wrapped", "yield", "return":
		return true
	}
	return false
}

// destination says whether the engine can write to s.
func destination(s string) bool {
	_, err := model.ParseDest(s)
	return err == nil
}

// flowSource says whether a flow can start at p. The written content of a writer (`.content`) is read here too.
func flowSource(p Position, s string) bool {
	if base, ok := strings.CutSuffix(s, model.ContentSuffix); ok {
		return (p.Base == BaseRecv || p.Base == BaseArg) && len(p.Steps) == 1 && base != ""
	}
	_, err := model.ParseSource(s)
	return err == nil
}

// splitPosition is the grammar.
func splitPosition(s string) (Position, bool) {
	p := Position{Text: s, Index: -1}
	end := strings.IndexAny(s, ".[")
	if end < 0 {
		end = len(s)
	}
	head, rest := s[:end], s[end:]
	switch head {
	case "recv":
		p.Base = BaseRecv
	case "args":
		p.Base = BaseArgs
	case "result":
		p.Base = BaseResult
	case "results":
		p.Base = BaseResults
	case "throw":
		p.Base = BaseThrow
	case "varargs":
		p.Base = BaseVarargs
	case "named":
		name, ok := strings.CutPrefix(rest, ".")
		if !ok {
			return p, false
		}
		n := identLen(name)
		if n == 0 {
			return p, false
		}
		p.Base, p.Name, rest = BaseNamed, name[:n], name[n:]
	default:
		var digits string
		var ok bool
		if digits, ok = strings.CutPrefix(head, "arg"); ok {
			p.Base = BaseArg
		} else if digits, ok = strings.CutPrefix(head, "result"); ok {
			p.Base = BaseResult
		} else if digits, ok = strings.CutPrefix(head, "vararg"); ok {
			p.Base = BaseVarargs
		} else {
			return p, false
		}
		n, ok := number(digits)
		if !ok {
			return p, false
		}
		p.Index = n
	}
	if rest == "..." && p.Base == BaseArg {
		p.Base = BaseArgsFrom
		return p, true
	}
	for rest != "" {
		var n int
		switch rest[0] {
		case '.':
			if strings.HasPrefix(rest, `."`) {
				n = identLen(rest[2:])
				if n == 0 || !strings.HasPrefix(rest[2+n:], `"`) {
					return p, false
				}
				step := "." + rest[2:2+n]
				if QuotedOnly(rest[2 : 2+n]) {
					step = rest[:n+3]
				}
				p.Steps = append(p.Steps, step)
				rest = rest[n+3:]
				continue
			}
			n = identLen(rest[1:])
			if n == 0 { // a member of a tuple: result.Some.0.1
				for n+1 < len(rest) && rest[n+1] >= '0' && rest[n+1] <= '9' {
					n++
				}
			}
			if n == 0 {
				return p, false
			}
			n++
			// `.yield[0]` is one step
			if rest[:n] == ".yield" && strings.HasPrefix(rest[n:], "[") {
				if i := strings.IndexByte(rest[n:], ']'); i > 0 {
					n += i + 1
				}
			}
		case '[':
			i := strings.IndexByte(rest, ']')
			if i < 0 {
				return p, false
			}
			in := rest[1:i]
			if d, ok := strings.CutPrefix(in, "arg"); ok {
				if _, ok := number(d); !ok {
					return p, false
				}
			} else if in != "" && in != "k" {
				return p, false
			}
			n = i + 1
		default:
			return p, false
		}
		p.Steps = append(p.Steps, rest[:n])
		rest = rest[n:]
	}
	return p, true
}

// number is a number as it is written in a position: digits, no sign, no leading zero.
func number(s string) (int, bool) {
	if s == "" || len(s) > 4 || (len(s) > 1 && s[0] == '0') {
		return 0, false
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, true
}

// identLen is the length of the identifier that s begins with, in bytes.
func identLen(s string) int {
	for i, r := range s {
		if !model.IdentifierRune(r, i == 0) {
			return i
		}
	}
	return len(s)
}
