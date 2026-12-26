package model

// Sink is a dangerous operation.
type Sink struct {
	Provenance `yaml:",inline"`
	Symbol     string `yaml:"symbol"`
	// Args are the argument positions (receiver excluded) that are dangerous.
	// Empty means every argument. Use "recv" in Selectors for the receiver.
	Args []int `yaml:"args"`
	// Named are the names of named parameters (Dart) that are dangerous, whatever their position:
	// `named: [kind]`. A call that does not pass the name has no such argument. The site is made from
	// the call, which carries the names of the parameters (ir.Instr.ArgNames): sites.sinksAt turns them
	// into positions, and what is read after that is Args.
	Named []string `yaml:"named"`
	// NamedUnresolved are the names of Named that no call of the symbol in the program has: a
	// misspelling, or a parameter that was renamed. sinksAt sets it, and the sink then reads the whole
	// call (the taint engine says so: named_unresolved). Not a field of the rules.
	NamedUnresolved []string `yaml:"-"`
	// UndecidedArg is set by the sites of a call whose when_arg_type cannot be decided: a value that reaches the sink
	// gives a note, not a finding. Not a field of the rules.
	UndecidedArg bool `yaml:"-"`
	// HeaderUnread is set by the sites of a call whose unless_header_set cannot be read to the end: every response that
	// the writer is seen to be has the header, but it may be another: a finding here has a note. Not a field of the rules.
	HeaderUnread bool `yaml:"-"`
	// Recv marks the receiver as dangerous too.
	Recv bool `yaml:"recv"`
	// SelfFirst is what the set of the row says (RuleSet.SelfFirst): the positions count the receiver as arg0. Not a
	// field of the rules: Merge and Expand set it.
	SelfFirst bool `yaml:"-"`
	// UsersUse says of a sink of a shipped rule (Origin) that a user's file has a use that it is made of. Not a field of
	// the rules: the layering sets it.
	UsersUse bool `yaml:"-"`
	// Varargs are the variadic elements that are dangerous (VarargSet). A sink that names them does not
	// take every argument for having no args.
	Varargs VarargSet `yaml:"varargs"`
	// Accepts lists the labels the sink reacts to. Empty means any label.
	Accepts  []string `yaml:"accepts"`
	Category string   `yaml:"category"`
	Match    string   `yaml:"match"`
	// WhenArgType makes the sink apply only to calls whose argument Arg may be
	// a value of one of Types (as the IR writes the type): fmt.Fprint writes to
	// a response only when its first argument is a net/http.ResponseWriter,
	// not when it is os.Stderr. The value is followed back inside the function
	// (conversions, variables, merges), so a response received as an io.Writer
	// counts; a value made elsewhere that may be of the type gives a note, not a
	// finding.
	WhenArgType *ArgTypeCond `yaml:"when_arg_type"`
	// UnlessArgEntry takes the sink away from a call whose map argument has the entry that the condition
	// names, written as constants (see ArgEntryCond).
	UnlessArgEntry *ArgEntryCond `yaml:"unless_arg_entry"`
	// UnlessArgValue takes the sink away from a call whose argument is a constant of the list (see ArgValueCond).
	UnlessArgValue *ArgValueCond `yaml:"unless_arg_value"`
	// UnlessHeaderSet takes the sink away from a call on a response object when a constant header was set on it
	// before, on every path (see HeaderSetCond).
	UnlessHeaderSet *HeaderSetCond `yaml:"unless_header_set"`
	// MaxImplementations bounds the expansion of match: implementations.
	MaxImplementations int `yaml:"max_implementations"`
	// Parts say, for a position, which part of the value is dangerous: the field (a list of names) below
	// it. A position that Args or Recv name is dangerous whole, whatever Parts say of it. With Parts
	// and no Args, only the positions of Parts are read.
	Parts []SinkPart `yaml:"parts"`
	// Field is the short form of one part: args: [1] with field: A.B, or recv: true with field: A.
	Field string `yaml:"field"`
}

// SinkPart is a position of a call and the field below it that is dangerous.
type SinkPart struct {
	// Arg is the position of an argument (the receiver is not one of them); Recv: true is the receiver.
	Arg  *int `yaml:"arg"`
	Recv bool `yaml:"recv"`
	// Named is the name of a named parameter (Dart) in place of Arg.
	Named string `yaml:"named"`
	// Field is the names of the fields from the value to the dangerous one, separated by dots. "[]" is
	// an element of a slice, an array or a map. The names are those the IR has; the steps that are
	// not names (the pointer behind a field, the pointer in an interface) are not written.
	Field string `yaml:"field"`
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
// Arg counts the arguments as args does: the receiver of a method is not one of them. Recv: true
// makes the condition on the type of the receiver instead (Arg is then not read). A call that has
// no receiver does not satisfy a condition on one.
type ArgTypeCond struct {
	Arg   int      `yaml:"arg"`
	Recv  bool     `yaml:"recv"`
	Types []string `yaml:"types"`
}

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
