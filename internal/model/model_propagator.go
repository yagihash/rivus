package model

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Sanitizer removes labels (and optionally adds others) from what flows from
// its inputs to its result.
type Sanitizer struct {
	Provenance `yaml:",inline"`
	Symbol     string `yaml:"symbol"`
	// Signature is the type that the row is for, as sigcheck reads it ("": the name alone). No key of a rule file sets it
	// yet; see Rules.DropMismatched.
	Signature string `yaml:"-"`
	// Drops lists the removed labels. "*" removes every label.
	Drops []string `yaml:"drops"`
	// Adds lists labels attached to values that had a dropped label, e.g.
	// "html_escaped": still dangerous for other sinks.
	Adds []string `yaml:"adds"`
	// Neutralises lists the categories of sinks that the sanitizer really makes the value safe for (xss for an HTML
	// escape). The value that comes out has the labels of Adds, and a sink accepts such a label unless its category
	// is in this list: the sanitizer hides the value from the sinks of these categories and from no others.
	// An empty list says that no category is neutralised (the value is only marked as having passed the
	// sanitizer). Absent (nil) is the old meaning: every sink of the dropped label is hidden from the value; a builtin
	// row must write it (TestSanitizersAreReviewed), and Adds is required with it.
	Neutralises *[]string `yaml:"neutralises"`
	// Flows overrides the default "all arguments flow to result0".
	Flows []Flow `yaml:"flows"`
	Match string `yaml:"match"`
	// SelfFirst is as Sink.SelfFirst.
	SelfFirst bool `yaml:"-"`
	// MaxImplementations bounds the expansion of match: implementations.
	MaxImplementations int `yaml:"max_implementations"`
	// AllowSanitizerExpansion must be set to expand a sanitizer over the
	// implementations of an interface. Over-matching a sanitizer makes taint
	// disappear (a missed flow), so it is off unless asked for.
	AllowSanitizerExpansion bool `yaml:"allow_sanitizer_expansion"`
}

// FlowsFor are the flows that the row moves values along in a call with or without a receiver: its Flows, and without
// any, every argument to the result, and the receiver too for a method: what it is called on is data as well
// (`text.Clean()`), and what the sanitizer does not drop goes on.
func (s Sanitizer) FlowsFor(receiver bool) []Flow {
	if len(s.Flows) > 0 {
		return s.Flows
	}
	flows := []Flow{{From: "args", To: "result"}}
	if receiver {
		flows = append(flows, Flow{From: "recv", To: "result"})
	}
	return flows
}

// Propagator describes how taint moves through a function without a body.
type Propagator struct {
	Provenance `yaml:",inline"`
	Symbol     string `yaml:"symbol"`
	// Signature is the type that the row is for, as Sanitizer.Signature.
	Signature string `yaml:"-"`
	Flows     []Flow `yaml:"flows"`
	// Pure says that no taint flows through the function: it neither
	// returns nor stores anything derived from its arguments (a mutex lock,
	// the clock). It replaces the guess that everything flows, and the
	// uncertainty that goes with the guess.
	Pure bool `yaml:"pure"`
	// NumericFlows are flows that are applied only with -numeric-taint, when a number or a bool carries taint: the digits of a number
	// formatted into a text (strconv.Itoa), the number that a text parses into (strconv.Atoi). Without that flag the number has none
	// to give and none to take, so the model stays as Flows or Pure say. A function that has them is not one whose input "stops at a number"
	// when the flag is on (no numeric_stop is noted).
	NumericFlows []Flow `yaml:"numeric_flows"`
	// FlowsUnlessBody says that Flows stand for a function whose body is not read (a comparison of a String, of a std type), and
	// that a call that has a callee whose body is read (the project's, or a dependency's) is told by that body alone: the model is not applied there.
	// A trait method that the project implements (`PartialEq::eq`) is called through a generic as well, and what a model says
	// of the callees outside the project must not be added to what an implementation of the project does with its arguments (a
	// `PartialEq` that ignores a field). That is for the whole row, so a row with this flag has no NumericFlows, Calls, Pure,
	// Reorders or Boundary (validation refuses them): the engine would apply them to a callee with a body.
	FlowsUnlessBody bool `yaml:"flows_unless_body"`
	// Reorders says that the function moves the elements of the collections it is given (an insert, a remove, a sort): what a
	// constant index named in them ("[k]") may be at another index after it. Its flows are still applied; a pure function
	// that is given a collection is taken for one that reorders it.
	Reorders bool `yaml:"reorders"`
	// Calls say that the function calls a function it was given (a callback), and with what: the
	// engine applies the summary of the function that was passed, at the call, with the values this
	// row names (CallRow). A row that has a ret also has flows that stand for it when the function
	// that was passed is not one that can be told (see CallRow.DerivedFlows).
	Calls []CallRow `yaml:"calls"`
	// SharedFields names fields of the result (a tuple's `0` and `1`) that are the same memory: what is written
	// through one is read through the others. The two ends of a channel are the case (`std::sync::mpsc::channel()`
	// gives `(Sender, Receiver)`: what a Sender sends, the Receiver receives). Said by position and not by type, so
	// that every channel made by the call is one queue of its own and two calls are never mixed.
	// A call with several results (Go: `io.Pipe()` gives `(*PipeReader, *PipeWriter)`) numbers them the same way.
	SharedFields []int `yaml:"shared_fields"`
	// Boundary marks a call that moves data between the code and a store that
	// rivus does not follow (a database, a cache): "stored_data". The call is
	// recorded as an uncertainty (stored_data_boundary), so that a place where
	// a second order flow may start or end is listed, not silent. A source
	// rule (field, out) says what comes back from it.
	Boundary string `yaml:"boundary"`
	Match    string `yaml:"match"`
	// MaxImplementations bounds the expansion of match: implementations.
	MaxImplementations int `yaml:"max_implementations"`
	// ReadsBody keeps the body of the function read in a file with replaces_bodies.
	ReadsBody bool `yaml:"reads_body,omitempty"`
	// replacing is set on a row that stands for bodies (RuleSet.markReplacing).
	replacing *ReplacingRow
	// readImpls and selfFirst are what the set of the row says (Rules.addSets): the marks of a symbol are those of its rows.
	readImpls, selfFirst bool
}

// Holds values of a global rule.
const (
	// HoldsNothing: what is written to the variable (and to what it points to) is not read back by anyone: it goes out of
	// the program (os.Stderr). Reading the variable gives no taint; the call that writes to it is still seen (a sink rule
	// may name it).
	HoldsNothing = "nothing"
	// HoldsEverything is the default, and undoes a rule that says nothing (a rule file of the project, over the built-in one).
	HoldsEverything = "everything"
)

// GlobalRule says what a package variable holds. It is for the variables that many functions use as the
// handle of a place the data goes out to: what was written to it is not data that others read.
type GlobalRule struct {
	Provenance `yaml:",inline"`
	// Symbol is the name of the variable with its package: os.Stderr.
	Symbol string `yaml:"symbol"`
	Holds  string `yaml:"holds"`
}

// ConfigRead names a function that reads configuration.
type ConfigRead struct {
	Provenance `yaml:",inline"`
	Symbol     string `yaml:"symbol"`
}

// The values of RunsRow.Runs.
const (
	// RunsReceiver says the receiver is what the function runs.
	RunsReceiver = "receiver"
	// RunsOperands says the function prints the operands at RunsRow.At (the slice of a variadic `...any` parameter): fmt
	// calls their methods by the rules of its verbs. RunsRow.Format is the argument of the format string, when there is one.
	RunsOperands = "operands"
	// RunsChain says the function asks the error at RunsRow.At, and the errors that it wraps, the methods of RunsRow.Methods.
	RunsChain = "chain"
	// RunsMethods says the function asks the interface value at RunsRow.At the methods of RunsRow.Methods.
	RunsMethods = "methods"
	// RunsTypeImpl (Rust) says that the call of the generic function `symbol::<T>` runs `<T as RunsRow.Trait>::RunsRow.Method` of the
	// program: std::mem::drop::<T> ends the life of its value, which runs `<T as Drop>::drop`.
	RunsTypeImpl = "type_impl"
	// RunsConvertsError (Rust) says that a call of a method of the trait `symbol` (`FromResidual`, which `?` calls) converts the error with
	// `<E as RunsRow.Trait>::RunsRow.Method` of the program. Methods are the methods of the trait that convert.
	RunsConvertsError = "converts_error"
	// RunsHeldClosures (Rust) says that a call of a method of the trait `symbol` named in RunsRow.Methods runs the closures that the
	// iterator it is called on holds in its type (the adapters `map` and `filter` only hold them).
	RunsHeldClosures = "held_closures"
	// RunsGivenClosures (Rust) says that a call of a method of the trait `symbol` named in RunsRow.Methods runs the closure that the call
	// itself is given (`fold::<B, {closure@..}>`).
	RunsGivenClosures = "given_closures"
)

// RunsRow says that a library function (one with no body in the project) runs code of the program that its operand is
// or holds. For Dart, a `sync*` or `async*` body does not run where the function is called, it runs where the Iterable
// or the Stream it made is consumed: `runs: receiver` on `dart:core#Iterable.toList` says that the call asks its receiver
// for every element, so the edge to the body of the generator is the edge of that call. For Go, `runs: operands` on
// `fmt.Println` says that the call runs the String, Error, ... methods of what it prints. A row of its own, not a field
// of a propagator: a propagator is a model of what the function does with values, and a function that only runs
// what it is given has none to give.
type RunsRow struct {
	Provenance `yaml:",inline"`
	Symbol     string `yaml:"symbol"`
	Runs       string `yaml:"runs"`
	// At is the argument that holds what runs (`arg0`): the operands, the error or the interface value. Not for receiver.
	At string `yaml:"at"`
	// Format is the argument of the format string of an `operands` function, when it has one.
	Format string `yaml:"format"`
	// Methods are the methods that a `chain` or `methods` function asks.
	Methods []string `yaml:"methods"`
	// Trait and Method are the impl that a Rust row (type_impl, converts_error) asks for: `<T as Trait>::Method`.
	Trait  string `yaml:"trait"`
	Method string `yaml:"method"`
}

// Flow moves taint between two positions of a call.
type Flow struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
	// Alias says that the result is the same storage as the argument (a call
	// that hands back a reference to what it was given: Deref::deref, a lock
	// guard): what is written through the result is written to the argument.
	// Without it a flow copies the taint, and the result is a value of its own.
	Alias bool `yaml:"alias"`
	// KeepShape says that what the argument holds below its root is carried to the same places below the result
	// (a copy of the subtree, as the built-in append does), not collected into the root of the result. A call that
	// hands back an element of a container (Index::index) has to say it: collected, the write to one field of
	// the element would be read back from every other field. A flow of a sanitizer collects, as without it.
	KeepShape bool `yaml:"keep_shape"`
	// ThroughPointer says that the argument is an interface that the call opens: what the pointer in it refers to is read
	// too, as a type assertion reads it (errors.AsType). It matters where the argument is a parameter, whose pointee is not
	// at its root. It goes with keep_shape.
	ThroughPointer bool `yaml:"through_pointer"`
	// SameShape says that the call only moves its argument, as it is: what the argument holds at a place is at the same place of
	// the destination (Rc::new, Mutex::new, Mutex::into_inner, Pin::new: a wrapper holds its value at its own root). The caller's cells are
	// copied, field by field, and so are the parts of a parameter that the function reads, so that a summary says which part of
	// the argument goes to which part of the destination. A call that wraps or opens what it moves (Option::unwrap, Vec::get) is
	// not the same shape: it says keep_shape, where what the argument holds is looked for at the places a wrapper has.
	SameShape bool `yaml:"same_shape"`
	// SameShapeIfTarget is SameShape for a call that stores into an argument a value of the type that argument points to
	// (errors.As): the flow keeps the shape only when the static type of the source is that type. Any other source (an interface,
	// a wrapper that the call looks through, a type that is not known) is collected into the root, as without the field.
	SameShapeIfTarget bool `yaml:"same_shape_if_target"`
	// Approximate says that the flow is a guess that the model makes (the output of an external program:
	// whether it carries the arguments depends on the program): the text is the reason. A finding whose
	// path goes through the flow has one uncertainty of kind model_approximation, with the reason as its
	// detail, so that it is not reported as a path without any uncertainty (C-8).
	Approximate string `yaml:"approximate"`
	// ContextDependent is set on the flow of an escaping function that is safe in some places of HTML and not in others (the
	// text says which): the value is not hidden from the sinks. An xss finding whose path goes through the flow has one
	// uncertainty of kind context_dependent_sanitizer, with the text as its detail; a finding of another category keeps the
	// note only in the notes of the path's steps.
	ContextDependent string `yaml:"context_dependent"`
	// Channel says that the flow goes through a channel (the Rust `Sender::send`, `Receiver::recv`): the hop has
	// the concurrency note that a hop of a Go channel has, because the order in which the values arrive is not modelled.
	Channel bool `yaml:"channel"`
	// Bare says that the flow does not read the named parts (`#value`, see Selector.Part) of what its source holds: the value itself
	// and what is below it, but not a part that a model wrote beside it (a validator's error holds the value without printing it).
	// It goes through a summary: a function that hands the value on with such a flow is read bare by its callers too. Without it a
	// flow reads the parts as it reads everything below the source.
	Bare bool `yaml:"bare"`
	// ErrorOperands says how a flow from the variadic arguments (`from: args`) reads the operands of the static type error
	// (ErrorOperandsBare, ErrorOperandsParts); empty reads them as every other operand. A printer writes the text of an
	// error, not the parts that a model keeps beside it.
	ErrorOperands string `yaml:"error_operands"`
	// Assumed is set on the flows that DerivedFlows makes (not read from a file): the use of the flow is
	// an assumed_call, and the text is its detail.
	Assumed string `yaml:"-"`
}

// Values of Flow.ErrorOperands.
const (
	// ErrorOperandsBare reads an error operand as a bare flow does (Flow.Bare).
	ErrorOperandsBare = "bare"
	// ErrorOperandsParts reads nothing but the parts of the error operands: for a result that wraps the error
	// (fmt.Errorf), to a named part of its own, so that its text does not show them and errors.As still finds them.
	ErrorOperandsParts = "parts"
)

// Modes of a call row.
const (
	CallModeCall  = "call"  // the callback is called, and the caller waits for it (the default)
	CallModeGo    = "go"    // it runs on its own (a thread, a task): what it does counts, and what it returns goes where ret says (a JoinHandle that join reads), if the row says
	CallModeDefer = "defer" // it runs later: the same
)

// CallsCheckedByCell is the value of checked_by of a row that a test cell holds (not a harness).
const CallsCheckedByCell = "cell"

// CallsCheckedByCell says that the rows of calls of the function are held by a test cell.
func (p *Propagator) CallsCheckedByCell() bool {
	return len(p.Calls) > 0 && p.Calls[0].CheckedBy == CallsCheckedByCell
}

// CallRow says that the function calls one of its arguments (or the receiver).
//
//	calls:
//	  - fn: arg0              # which function value is called (recv or argN; the receiver is not counted in argN)
//	    with: [recv]          # what it is called with, parameter by parameter (recv, argN; to pass nothing write {param: N, from: none})
//	    ret: result0          # where its result goes (result, resultN, recv, argN; leave it out when the result is dropped)
//	    throw: result0        # where what it throws goes (the same; leave it out and it is thrown out of the caller)
//	    writes: {0: recv}     # where what it writes through its parameter N goes, besides the value that was given
//	    mode: call            # call (default), go or defer
//	    checked_by: cell      # a row of a package (not the standard library): a test cell holds it, no harness runs it
//
// The names are the positions of the call, as flows names them. Whole values only (no projection:
// `recv` is the receiver with what is inside it), which is what flows does too.
type CallRow struct {
	Fn string `yaml:"fn"`
	// Method is, instead of Fn, the method of the same trait that a provided (default) method of the library calls
	// on its receiver (`std::io::Write::write_all` calls `write`): the implementations of it that the program has are
	// called, with the receiver and With. The positions of a row with a method count every operand of the call, the
	// receiver first (arg0), as the models of Rust do.
	Method string `yaml:"method"`
	// On, with Method (Go and Dart), is the operand of the call whose method is called instead of a method of the
	// receiver's trait: recv or argN, counted as in a row of Fn (the receiver is not an argN). The method is looked up
	// in the type of the operand (Dart: inherited ones, and the overrides of the subtypes; Go: the concrete type, or
	// when the operand is of an interface type, the implementations that OnImpls has). With is what the method is
	// given after its receiver, as in a row of Fn. In Method, {Self} is the name of the class (Go: the type) whose
	// method is being called, the one that the row is written for.
	On string `yaml:"on"`
	// SelfStripSuffix is taken from the end of the name that {Self} stands for (`LitImpl` with `Impl` is `Lit`).
	SelfStripSuffix string `yaml:"self_strip_suffix"`
	// OnImpls are, for a row with On of Go, the methods of the code under analysis that implement the methods named by
	// Method of the interface that is the declared type of the operand, by method name. The expansion of the rules
	// fills it (the Go program says which types implement an interface); it is not read from a file.
	OnImpls map[string][]string `yaml:"-"`
	// With is what the callback is called with, parameter by parameter from the first: entry k fills
	// parameter k, and "" fills none. The YAML is a list of positions (`[arg1, recv]`), or of
	// `{param: 1, from: recv}` that say the parameter by number (`from: none` leaves it empty), so that
	// a row for a callback of (ctx, m) can fill m alone: `[{param: 1, from: recv}]`.
	With WithList `yaml:"with"`
	// Params is the number of parameters of the callback, when the row says it (optional): the load then
	// warns of a `with` that does not fill them (CallWarnings). nil is "not written"; `params: 0` is written and
	// means a callback with no parameters (`(*sync.Once).Do`), so any `with` is warned of.
	Params *int           `yaml:"params"`
	Ret    string         `yaml:"ret"`
	Throw  string         `yaml:"throw"`
	Writes map[int]string `yaml:"writes"`
	Mode   string         `yaml:"mode"`
	// CheckedBy says how the row is held to what the library really does. Empty: a harness calls the function
	// (cmd/rivus TestZooCallbacks*; the standard library only, since a harness runs the code). "cell": a test cell
	// goes through the row and its marks (@sink, @miss) hold the flow at the level of the analysis; the row is
	// not called by a harness (a package of a third party is not run). For the rows of a package, not of a standard
	// library; all the rows of one function say it or none does (section 3).
	CheckedBy string `yaml:"checked_by"`
	// Assumed, when set, is the text of the assumed_call note that the use of the row carries: the rows that the
	// engine makes for the function values given to a function of a declared package (not read from a file).
	Assumed string `yaml:"-"`
}

// WithList is the `with` of a row of calls (see CallRow.With).
type WithList []string

// UnmarshalYAML reads the two forms of with: positions in order, or {param: N, from: position} entries.
func (w *WithList) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.SequenceNode {
		return fmt.Errorf("line %d: with is a list of positions (recv, argN) or of {param: N, from: position}", n.Line)
	}
	var out []string
	given := map[int]bool{} // the parameters that an entry gave (a from: none leaves "" in out, so out alone cannot tell)
	named, plain := false, false
	for _, e := range n.Content {
		switch e.Kind {
		case yaml.ScalarNode:
			plain = true
			if e.Value == "" {
				return fmt.Errorf("line %d: a with entry is a position (recv, argN); {param: N, from: none} leaves a parameter empty", e.Line)
			}
			out = append(out, e.Value)
		case yaml.MappingNode:
			named = true
			param, from := -1, ""
			seenFrom := false
			for i := 0; i+1 < len(e.Content); i += 2 {
				k, v := e.Content[i], e.Content[i+1]
				switch k.Value {
				case "param":
					if err := v.Decode(&param); err != nil || param < 0 || param > 31 {
						return fmt.Errorf("line %d: with.param is the number of the parameter of the callback, from 0", v.Line)
					}
				case "from":
					// a position, or none: a list or a mapping, and an empty value (`from:` alone), are not "leave the parameter empty"
					if v.Kind != yaml.ScalarNode || v.Value == "" {
						return fmt.Errorf("line %d: with.from is a position (recv, argN) or none", v.Line)
					}
					seenFrom = true
					from = v.Value
					if from == "none" {
						from = ""
					}
				default:
					return fmt.Errorf("line %d: with: %q is not a key of {param, from}", k.Line, k.Value)
				}
			}
			if param < 0 || !seenFrom {
				return fmt.Errorf("line %d: a with entry of the named form has param and from", e.Line)
			}
			for len(out) <= param {
				out = append(out, "")
			}
			if given[param] {
				return fmt.Errorf("line %d: with: parameter %d is given twice", e.Line, param)
			}
			given[param] = true
			out[param] = from
		default:
			return fmt.Errorf("line %d: a with entry is a position or {param: N, from: position}", e.Line)
		}
	}
	if named && plain {
		return fmt.Errorf("line %d: with: write every entry as a position or every entry as {param, from}, not both", n.Line)
	}
	*w = out
	return nil
}

// DerivedFlows are the flows that stand for the rows of calls when the function that was passed
// cannot be told (it is a parameter, read from memory, one of more than four): what goes in
// (with) comes out (ret), whole, and each use says assumed_call. A flow that is written is added to
// these, not replaced by them. A row without a ret or without a with has none: nothing is carried.
func (p *Propagator) DerivedFlows(row int) []Flow {
	c := p.Calls[row]
	if c.Ret == "" || c.Mode == CallModeGo || c.Mode == CallModeDefer {
		return nil
	}
	var out []Flow
	for _, w := range c.With {
		if w == "" {
			continue
		}
		text := "assumed_call: the function given to " + p.Symbol + " is not known here: what it is called with is taken to come out as what it returns"
		if c.Assumed != "" {
			text = c.Assumed
		}
		out = append(out, Flow{From: w, To: c.Ret, Assumed: text})
	}
	return out
}

// Position kinds of a Selector.
const (
	SelRecv   = "recv"
	SelArg    = "arg"
	SelResult = "result"
)

// Selector addresses a position of a call.
type Selector struct {
	Kind  string // SelRecv, SelArg, SelResult, or SelVararg (the `from` and `to` of a flow only: model_vararg.go)
	Index int
	All   bool // "args" or "results": every argument/result
	// Content is the written content of the position (`recv.content`, `arg0.content`): what a writer
	// holds of the data written to it, as a step of its own below the value, beside the fields of
	// the value. Only a destination (`to:`) of a flow can say it (ParseDest).
	Content bool
	// Cell is the cell of a collection that a source (`from:`) reads: `recv[k]` is what a map holds under its keys, `recv[]`
	// what it holds as values (the cells that an index_store writes: internal/taint/transfer.go). Empty: the whole position.
	// Only a recv or an argN has one as a source; a destination also takes a single result (ParseDest: `to: "recv[k]"` writes to
	// the keys of a map, `to: "recv[]"` to its values, as an index_store of a keyed element does; `to: "result[]"` to the values
	// of the map that the call returns).
	Cell string
	// KeyArg is, for `argN[argM]` and `recv[argM]`, the position of the argument M that names the key: the cell is the one of that key
	// where the argument is a constant (a string or an integer literal), and any key ("[]") where it is not. KeyArg is M+1 (0:
	// none), and Cell is "[]". `argN[argM]` is the cell of a map: where the position holds no map (a Vec that the same generic model
	// is applied to), the whole position is meant, as with no cell. `recv[argM]` is a part of a receiver of any type (a generated
	// accessor whose argument picks the field: `recv[arg0]` of `$_getSZ(0)`).
	KeyArg int
	// Field is a field of the result that a destination writes to (`result.0`, `result.Some.0.1`: model_field.go): the steps below the
	// result joined with "/". Empty: the whole result.
	Field string
	// Part is a named part of the position (`recv.value`, `result.value`, `result[].value`): a step `#<name>` of its own below
	// the value, as the content step is, so what is written to it is held apart from the value as a whole (a validator's
	// error holds the value but does not print it). A destination names it for every position; a source (`from: recv.value`)
	// only for recv or argN. Empty: no part.
	Part string
}

// PartStep is the step of the part that a model names, in an access path.
func PartStep(name string) string { return "#" + name }

// splitPart splits `base.<name>` where name is the name of a part: an identifier that is no keyword of a model's
// position (`content`, a variant of an Option or a Result). ok is false for every other text, which the parsers read as before.
func splitPart(s string) (base, name string, ok bool) {
	i := strings.LastIndexByte(s, '.')
	if i < 0 {
		return "", "", false
	}
	name = s[i+1:]
	if name == "" || name == "content" || variantFields[name] {
		return "", "", false
	}
	for k, r := range name {
		letter := r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		if !letter && (k == 0 || r < '0' || r > '9') {
			return "", "", false
		}
	}
	return s[:i], name, true
}

// ContentSuffix is how a model names the content step of a destination, and ContentStep is the step it
// is in an access path. A step that is no field name of any language: a field of the writer (a file name,
// a setting) is never a read of what was written to it.
const (
	ContentSuffix = ".content"
	ContentStep   = "#content"
)

// ParseDest parses the destination of a flow: a Selector, or `recv.content` / `argN.content`, the content
// of a writer (a destination that is not a result), or `recv[k]` / `recv[]` / `argN[k]` / `argN[]` / `result[k]` / `result[]`
// (`resultN` too), a cell of a collection that the flow writes to (Selector.Cell). A result's cell is what a function that
// copies a map gives back: the values of its argument as the values of the result, the keys as the keys.
func ParseDest(s string) (Selector, error) {
	if sel, ok := parseVararg(s); ok {
		return sel, nil
	}
	if base, name, ok := splitPart(s); ok {
		sel, err := parseDestWhole(base)
		if err != nil || sel.All || sel.Content || sel.Field != "" || sel.Part != "" || sel.KeyArg != 0 {
			return Selector{}, fmt.Errorf("invalid destination %q (a part `.%s` goes with recv, argN, result or result[] only)", s, name)
		}
		sel.Part = name
		return sel, nil
	}
	return parseDestWhole(s)
}

// parseDestWhole is ParseDest for a destination that names no part.
func parseDestWhole(s string) (Selector, error) {
	if sel, ok, err := parseResultField(s); ok {
		return sel, err
	}
	if sel, ok, err := parseKeyedCell(s); ok {
		return sel, err
	}
	for _, cell := range []string{"[k]", "[]"} {
		if base, ok := strings.CutSuffix(s, cell); ok {
			sel, err := ParseSelector(base)
			if err != nil || sel.All {
				return Selector{}, fmt.Errorf("invalid destination %q (%s is for recv, argN or a result)", s, cell)
			}
			sel.Cell = cell
			return sel, nil
		}
	}
	if base, ok := strings.CutSuffix(s, ContentSuffix); ok {
		sel, err := ParseSelector(base)
		if err != nil || sel.Kind == SelResult || sel.All {
			return Selector{}, fmt.Errorf("invalid destination %q (%s is for recv or argN)", s, ContentSuffix)
		}
		sel.Content = true
		return sel, nil
	}
	return ParseSelector(s)
}

// ParseSource parses the source of a flow (`from:`): a Selector, or `recv[k]` / `recv[]` / `argN[k]` / `argN[]`, a cell of a
// collection (Selector.Cell). Only the `from` of a flow that is not an alias reads a cell; every other place that names a
// position (`calls:`, a destination) takes ParseSelector, which refuses one.
func ParseSource(s string) (Selector, error) {
	if sel, ok := parseVararg(s); ok {
		return sel, nil
	}
	if base, name, ok := splitPart(s); ok {
		sel, err := ParseSelector(base)
		if err != nil || sel.Kind == SelResult || sel.All {
			return Selector{}, fmt.Errorf("invalid selector %q (a part `.%s` is for recv or argN)", s, name)
		}
		sel.Part = name
		return sel, nil
	}
	if sel, ok, err := parseKeyedCell(s); ok {
		return sel, err
	}
	for _, cell := range []string{"[k]", "[]"} {
		if base, ok := strings.CutSuffix(s, cell); ok {
			sel, err := ParseSelector(base)
			if err != nil || sel.Kind == SelResult || sel.All {
				return Selector{}, fmt.Errorf("invalid selector %q (%s is for recv or argN)", s, cell)
			}
			sel.Cell = cell
			return sel, nil
		}
	}
	return ParseSelector(s)
}

// parseKeyedCell parses `argN[argM]` and `recv[argM]` (Selector.KeyArg). ok is false where s is not of that form.
func parseKeyedCell(s string) (sel Selector, ok bool, err error) {
	i := strings.IndexByte(s, '[')
	if i < 0 || !strings.HasSuffix(s, "]") || !strings.HasPrefix(s[i+1:], "arg") {
		return Selector{}, false, nil
	}
	base, err1 := ParseSelector(s[:i])
	key, err2 := ParseSelector(s[i+1 : len(s)-1])
	if err1 != nil || err2 != nil || (base.Kind != SelArg && base.Kind != SelRecv) || base.All || key.Kind != SelArg || key.All {
		return Selector{}, true, fmt.Errorf("invalid cell %q (argN[argM] names the cell of the key that argM is, of the map argN; recv[argM] the part of the receiver that argM picks)", s)
	}
	base.Cell = "[]"
	base.KeyArg = key.Index + 1
	return base, true, nil
}

// ParseSelector parses "recv", "arg0", "args", "result", "result1", "results".
func ParseSelector(s string) (Selector, error) {
	switch s {
	case "recv":
		return Selector{Kind: SelRecv}, nil
	case "args":
		return Selector{Kind: SelArg, All: true}, nil
	case "result":
		return Selector{Kind: SelResult}, nil
	case "results":
		return Selector{Kind: SelResult, All: true}, nil
	}
	for _, p := range []struct{ prefix, kind string }{{"arg", SelArg}, {"result", SelResult}} {
		if rest, ok := strings.CutPrefix(s, p.prefix); ok {
			// the digits of a number and nothing else: strconv.Atoi takes a sign and leading zeros (arg+1 and arg01 were arg1)
			if rest == "" || (len(rest) > 1 && rest[0] == '0') || strings.Trim(rest, "0123456789") != "" {
				break
			}
			n, err := strconv.Atoi(rest)
			if err != nil {
				break
			}
			return Selector{Kind: p.kind, Index: n}, nil
		}
	}
	return Selector{}, fmt.Errorf("invalid selector %q (want recv, argN, args, result, resultN or results)", s)
}

// AtReceiver reports whether the position is the receiver: `recv`, or `arg0` in a set with self_first.
func (s Selector) AtReceiver(selfFirst bool) bool {
	return s.Kind == SelRecv || selfFirst && s.Kind == SelArg && s.Index == 0
}

// Operand is the place that the selector names among the operands of a call, as the instruction lists them
// (the receiver first when the call has one), or -1 when it names none (a result, every argument, a receiver the
// call does not have).
func (s Selector) Operand(hasRecv bool) int {
	switch {
	case s.Kind == SelRecv && hasRecv:
		return 0
	case s.Kind == SelArg && !s.All:
		if hasRecv {
			return s.Index + 1
		}
		return s.Index
	}
	return -1
}

// FnOperand is the place among the operands of the call of the function that the row says is called, or -1
// (a row that names a method, or a selector that is not an operand).
func (c CallRow) FnOperand(hasRecv bool) int {
	if c.Method != "" {
		return -1
	}
	sel, err := ParseSelector(c.Fn)
	if err != nil {
		return -1
	}
	return sel.Operand(hasRecv)
}

// WithOperands are, for each parameter of the function that the row calls, the place among the operands of the call
// of what fills it, or -1 when it fills none.
func (c CallRow) WithOperands(hasRecv bool) []int {
	out := make([]int, len(c.With))
	for k, t := range c.With {
		out[k] = -1
		if sel, err := ParseSource(t); err == nil {
			out[k] = sel.Operand(hasRecv) // a cell is held by its operand: the operand is where the value comes from
		}
	}
	return out
}

// CheckFlowsUnlessBody refuses a row with FlowsUnlessBody that says something that would be applied to a callee whose
// body is read.
func (p *Propagator) CheckFlowsUnlessBody() error {
	switch {
	case !p.FlowsUnlessBody:
	case len(p.NumericFlows) > 0 || len(p.Calls) > 0:
		return errors.New("flows_unless_body leaves a callee whose body is read to that body alone, so it cannot have numeric_flows or calls (they would be applied there)")
	// pure, reorders and boundary are applied to a callee whose body is read too (the engine reads them before
	// flows_unless_body), so a row that says them with flows_unless_body would contradict it. The cut of a model that is not
	// a built-in one is only recorded for the call (suppressedByCut) and changes nothing that flows, so it is not refused here.
	case p.Pure || p.Reorders || p.Boundary != "":
		return errors.New("flows_unless_body leaves a callee whose body is read to that body alone, so it cannot have pure, reorders or boundary (they would be applied there)")
	}
	return nil
}
