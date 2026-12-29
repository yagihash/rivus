package model

// Facts are the conditions on what a call is given that are read from constants, at most one of each kind.
type Facts struct {
	// ArgValue: an argument is a constant of the list (see ArgValueCond).
	ArgValue *ArgValueCond
	// ArgEntry: the map argument has the entry that the condition names, written as constants (see ArgEntryCond).
	ArgEntry *ArgEntryCond
	// HeaderSet: a constant header was set on the response object before the call, on every path (see HeaderSetCond).
	HeaderSet *HeaderSetCond
}

// Sink is a dangerous operation.
type Sink struct {
	Provenance
	Symbol string
	// Args are the argument positions (receiver excluded) that are dangerous.
	// Empty means every argument (NoArgs for a sink of the receiver alone).
	Args []int
	// Named are the names of named parameters (Dart) that are dangerous, whatever their position:
	// `named: [kind]`. A call that does not pass the name has no such argument. The site is made from
	// the call, which carries the names of the parameters (ir.Instr.ArgNames): sites.sinksAt turns them
	// into positions, and what is read after that is Args.
	Named []string
	// NamedUnresolved are the names of Named that no call of the symbol in the program has: a
	// misspelling, or a parameter that was renamed. sinksAt sets it, and the sink then reads the whole
	// call (the taint engine says so: named_unresolved). Not a field of the rules.
	NamedUnresolved []string
	// UndecidedArg is set by the sites of a call whose when_arg_type cannot be decided: a value that reaches the sink
	// gives a note, not a finding. Not a field of the rules.
	UndecidedArg bool
	// HeaderUnread is set by the sites of a call whose UnlessHeaderSet cannot be read to the end: every response that
	// the writer is seen to be has the header, but it may be another: a finding here has a note. Not a field of the rules.
	HeaderUnread bool
	// CallerMustSetHeader is set by the sites of a call whose Only.HeaderSet is not seen in this function, while a
	// caller says what the writer is: the sink applies only through a caller that set the header. Not a field of the rules.
	CallerMustSetHeader bool
	// FieldWrite says that the sink is an assignment, not a call: Symbol is a type and the names of the fields below it
	// ("pkg.Type.F.G"), and the dangerous value is what is assigned there (internal/sites, fieldwrite.go). It names no
	// position.
	FieldWrite bool `json:",omitempty"`
	// OnReturn says that the sink is what a function holds when it returns, not a call: Symbol is a type and one field
	// of it that a function is assigned to ("pkg.Type.F"; sites.CheckExitFields), and the dangerous values are
	// what that function leaves at the places of the sink, which count its parameters (Args and Parts.Arg), when it
	// returns (internal/sites, exit.go).
	OnReturn bool `json:",omitempty"`
	// Where is where an OnReturn sink is written ("file:line"), to refuse it once the types of the program are read.
	Where string `json:"-" yaml:"-"`
	// Recv marks the receiver as dangerous too.
	Recv bool
	// SelfFirst says that the positions count the receiver as arg0 (RuleSet.selfFirst). Not a field of the rules: Merge
	// and Expand set it.
	SelfFirst bool
	// UsersUse says of a sink of a shipped rule (Origin) that a user's file has a use that it is made of. Not a field of
	// the rules: the layering sets it.
	UsersUse bool
	// OfRow says that a use of the row of the function makes the sink, not only a rule that names the function. Not a
	// field of the rules: the lowering of model files sets it.
	OfRow bool `json:"-" yaml:"-"`
	// of is where the sink of the index comes from. Not a field of the rules.
	of rowFrom
	// Varargs are the variadic elements that are dangerous (VarargSet). A sink that names them does not
	// take every argument for having no args.
	Varargs VarargSet
	// Accepts lists the labels the sink reacts to. Empty means any label.
	Accepts  []string
	Category string
	Match    string
	// WhenArgType makes the sink apply only to calls whose argument Arg may be
	// a value of one of Types (as the IR writes the type): fmt.Fprint writes to
	// a response only when its first argument is a net/http.ResponseWriter,
	// not when it is os.Stderr. The value is followed back inside the function
	// (conversions, variables, merges), so a response received as an io.Writer
	// counts; a value made elsewhere that may be of the type gives a note, not a
	// finding.
	WhenArgType *ArgTypeCond
	// Unless takes the sink away from a call that one of its facts holds at (`not_when`).
	Unless Facts `json:",omitzero"`
	// Only takes the sink away from a call unless every one of its facts holds at it (`only_when`). A fact holds at
	// the same calls on either side, so a fact that cannot be decided leaves the sink of Unless and not that of Only.
	Only Facts `json:",omitzero"`
	// MaxImplementations bounds the expansion of match: implementations.
	MaxImplementations int
	// Parts say, for a position, which part of the value is dangerous: the field (a list of names) below
	// it. A position that Args or Recv name is dangerous whole, whatever Parts say of it. With Parts
	// and no Args, only the positions of Parts are read.
	Parts []SinkPart
	// Field is the short form of one part: args: [1] with field: A.B, or recv: true with field: A.
	Field string
}

// NoArgs is Args of a sink that takes no argument, only the receiver: no position would be every argument. It is a
// position that no call has, so WholeArgs gives none.
func NoArgs() []int { return []int{-1} }

// SinkPart is a position of a call and the field below it that is dangerous.
type SinkPart struct {
	// Arg is the position of an argument (the receiver is not one of them); Recv: true is the receiver.
	Arg  *int
	Recv bool
	// Named is the name of a named parameter (Dart) in place of Arg.
	Named string
	// Field is the names of the fields from the value to the dangerous one, separated by dots. "[]" is
	// an element of a slice, an array or a map. The names are those the IR has; the steps that are
	// not names (the pointer behind a field, the pointer in an interface) are not written.
	Field string
}

// PartList is the parts of the sink: Parts, or the one that the short form (field) makes.
func (s *Sink) PartList() []SinkPart {
	if s.Field == "" {
		return s.Parts
	}
	switch {
	case len(s.Args) == 1 && !s.Recv && len(s.Named) == 0:
		a := s.Args[0]
		return []SinkPart{{Arg: &a, Field: s.Field}}
	case len(s.Args) == 0 && !s.Recv && len(s.Named) == 1:
		return []SinkPart{{Named: s.Named[0], Field: s.Field}}
	case len(s.Args) == 0 && s.Recv:
		return []SinkPart{{Recv: true, Field: s.Field}}
	}
	return nil
}

// HasParts reports whether the sink names parts of its values.
func (s *Sink) HasParts() bool { return s.Field != "" || len(s.Parts) > 0 }

// WholeArgs are the positions of the arguments (out of n) that are dangerous whole. A sink with parts
// reads whole only the positions that args names: its parts are for the rest, and no args does not
// mean every argument (as it does for a sink without parts).
func (s *Sink) WholeArgs(n int) []int {
	if s.Field != "" {
		return nil // the short form: its one position is the part
	}
	if len(s.Args) == 0 && !s.HasParts() && len(s.Named) == 0 && s.Varargs.Empty() {
		out := make([]int, n)
		for i := range out {
			out[i] = i
		}
		return out
	}
	var out []int
	for _, i := range s.Args {
		if i >= 0 && i < n {
			out = append(out, i)
		}
	}
	if s.Varargs.All && n > 0 {
		out = append(out, n-1) // every element is the slice that they are packed in
	}
	return out
}

// WholeRecv reports whether the receiver is dangerous whole.
func (s *Sink) WholeRecv() bool { return s.Recv && s.Field == "" }

// ArgTypeCond is a condition on the type of the value of an argument: its static type, or the static type of a value
// that it comes from inside the function. When that cannot be decided, the sink gives a note.
//
// Of says which value the condition is about. Arg counts the arguments as args does (the receiver of a method is not one
// of them) for CondArg, and the variadic arguments from 0 for CondVararg; it is not read for CondRecv. A call that has no
// receiver does not satisfy a condition on one, and a call that is not given the variadic argument does not satisfy a
// condition on it.
type ArgTypeCond struct {
	Of    CondOf
	Arg   int
	Types []string
}

// CondOf is which value of a call a condition on a type is about.
type CondOf uint8

// The values of CondOf.
const (
	CondArg CondOf = iota
	CondRecv
	CondVararg
)

// Holds reports whether the type satisfies the condition.
func (c *ArgTypeCond) Holds(t string) bool {
	if c == nil {
		return true
	}
	for _, x := range c.Types {
		if x == t {
			return true
		}
	}
	return false
}

// TypeCanonicalizer gives the type behind the aliases of a type name (ir.TypeCanon).
type TypeCanonicalizer interface{ Canon(string) string }

// HoldsWith is Holds, where a type and the same type under another name (an
// alias) are the same: canon gives the name of the type behind the aliases.
func (c *ArgTypeCond) HoldsWith(t string, canon TypeCanonicalizer) bool {
	if c == nil || c.Holds(t) {
		return true
	}
	ct := canon.Canon(t)
	for _, x := range c.Types {
		if canon.Canon(x) == ct {
			return true
		}
	}
	return false
}
