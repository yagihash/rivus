package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sigcheck"
	"github.com/yagihash/rivus/internal/sites"
)

// argPlace is what a row of a user's file names of a call: an argument, by a number (name is "") or by the name of a named
// parameter, or the receiver whole.
type argPlace struct {
	index int
	name  string
	// recv: the receiver (index and name are then not read)
	recv bool
	// vararg: index counts the variadic arguments, which only a variadic function has
	vararg bool
	// selfFirst says that index counts the receiver as arg0 (model.Sink.SelfFirst, model.Source.ArgsCountRecv).
	selfFirst bool
}

func (p argPlace) String() string {
	if p.recv {
		return "recv"
	}
	if p.name != "" {
		return "named." + p.name
	}
	if p.vararg {
		return "vararg" + strconv.Itoa(p.index)
	}
	return "arg" + strconv.Itoa(p.index)
}

// sinkPlaces are the arguments that a sink names, those that its conditions look at too: a condition on an argument that
// no call has takes the sink away (WhenArgType) or never holds (the others). The variadic elements (Varargs) are not
// among them: how many there are is for each call to say. A condition on a variadic element is, for a function that is
// not variadic has none.
func sinkPlaces(s model.Sink, selfFirst bool) []argPlace {
	var out []argPlace
	for _, i := range s.Args {
		if i >= 0 { // not model.NoArgs
			out = append(out, argPlace{index: i, selfFirst: selfFirst})
		}
	}
	if s.WholeRecv() {
		out = append(out, argPlace{recv: true})
	}
	for _, n := range s.Named {
		out = append(out, argPlace{name: n})
	}
	for _, p := range s.PartList() {
		switch {
		case p.Arg != nil:
			out = append(out, argPlace{index: *p.Arg, selfFirst: selfFirst})
		case p.Named != "":
			out = append(out, argPlace{name: p.Named})
		}
	}
	arg := func(i int) { out = append(out, argPlace{index: i, selfFirst: selfFirst}) }
	if c := s.WhenArgType; c != nil {
		switch c.Of {
		case model.CondArg:
			arg(c.Arg)
		case model.CondVararg:
			out = append(out, argPlace{index: c.Arg, vararg: true})
		}
	}
	for _, f := range []model.Facts{s.Unless, s.Only} {
		if c := f.ArgEntry; c != nil {
			if c.Arg != nil {
				arg(*c.Arg)
			} else {
				out = append(out, argPlace{name: c.Named})
			}
		}
		if c := f.ArgValue; c != nil {
			arg(c.Arg)
		}
		if c := f.HeaderSet; c != nil && c.Arg != nil {
			arg(*c.Arg)
		}
	}
	return out
}

// sourcePlaces are the arguments that a source names: those that a function receives the values at (Params), those that a
// call writes them to (Out) and the one that is the function that gets them (Operand). The parameters of that function
// (From, To) are not among them: they are for the function that each call is given to say.
func sourcePlaces(s model.Source, selfFirst bool) []argPlace {
	indexes := slices.Concat(s.Params, s.Out)
	if s.Operand != nil {
		indexes = append(indexes, *s.Operand)
	}
	var out []argPlace
	for _, i := range indexes {
		out = append(out, argPlace{index: i, selfFirst: selfFirst})
	}
	return out
}

// propagatorPlaces are the arguments that the flows and the calls of a propagator name, the key of a cell (`arg0[arg1]`)
// too. The receiver, every argument (args), the variadic ones and the results are not places of one argument.
func propagatorPlaces(p model.Propagator, selfFirst bool) []argPlace {
	var out []argPlace
	add := func(text string, parse func(string) (model.Selector, error), selfFirst bool) {
		sel, err := parse(text)
		if err != nil {
			return // nothing is written there (a call that drops its result, a parameter that is left empty)
		}
		if sel.Kind == model.SelArg && !sel.All {
			out = append(out, argPlace{index: sel.Index, selfFirst: selfFirst})
		}
		if sel.KeyArg > 0 {
			out = append(out, argPlace{index: sel.KeyArg - 1, selfFirst: selfFirst})
		}
	}
	for _, f := range slices.Concat(p.Flows, p.NumericFlows) {
		add(f.From, model.ParseSource, selfFirst)
		add(f.To, model.ParseDest, selfFirst)
	}
	for _, c := range p.Calls {
		// the positions of a row with a method count every operand of the call, the receiver first (model.CallRow.Method)
		self := selfFirst || c.Method != ""
		add(c.Fn, model.ParseSelector, self)
		for _, w := range c.With {
			add(w, model.ParseSource, self)
		}
		add(c.Ret, model.ParseDest, self)
	}
	return out
}

// argShape is what the declarations and the calls of one name say of its arguments.
type argShape struct {
	// plain and self are the most arguments that one of them has, without the receiver and with it.
	plain, self int
	// sliceLast: the last argument of one of them in Go is a slice, so it may be the variadic one.
	sliceLast bool
	// recv: one of them has a receiver.
	recv bool
	// found: a declaration or a call of the name was read. Without one there is nothing to say of its arguments.
	// exact: a call has the name as its own symbol, so it was resolved to this function and names every named parameter of
	// it. A call that only may reach it (dynamic dispatch, a call of the method that it overrides) does not.
	found, exact bool
	// callNames are the named parameters that the calls have (also those that a call leaves out), declNames the parameters
	// of the Dart declarations, which do not say whether they are named.
	callNames, declNames map[string]bool
}

// argShapes are the shapes of the names that rows of a user's file name an argument of; a name with `/v*` stands for the
// majors of a module.
type argShapes map[string]*argShape

// each calls f with the shape of every wanted name that sym is.
func (a argShapes) each(sym string, f func(*argShape)) {
	if len(a) == 0 || sym == "" {
		return
	}
	names := symbolNames(sym)
	for want, shape := range a {
		for _, n := range names {
			if model.MatchMajor(want, n) {
				f(shape)
				break
			}
		}
	}
}

func isSliceType(t ir.TypeID) bool { return strings.HasPrefix(string(t), "[]") }

// declared adds the declaration of a function.
func (a argShapes) declared(f *ir.Func) {
	note := func(s *argShape) {
		s.found = true
		n := 0
		var last ir.TypeID
		for _, p := range f.Params {
			if p.Captured {
				continue
			}
			n, last = n+1, p.Type
			if p.Name != "" && ir.LangOf(f.ID) == ir.LangDart {
				s.declNames[p.Name] = true
			}
		}
		plain := n
		if f.Recv && n > 0 {
			plain--
		}
		s.plain, s.self = max(s.plain, plain), max(s.self, n)
		s.recv = s.recv || f.Recv
		s.sliceLast = s.sliceLast || plain > 0 && ir.LangOf(f.ID) == ir.LangGo && isSliceType(last)
	}
	a.each(f.Symbol, note)
	if string(f.ID) != f.Symbol {
		a.each(string(f.ID), note)
	}
}

// called adds a call in the function f, under its symbol and its function. Its candidates are not asked: they are chosen
// to take the arguments of the call, so their declarations have every place that it could add to them.
func (a argShapes) called(f *ir.Func, in *ir.Instr) {
	if len(a) == 0 {
		return
	}
	c := in.Callee
	dynamic := c.Kind == ir.CalleeDynamic
	hasRecv := dynamic || c.Kind == ir.CalleeStatic && c.Recv
	plain := len(in.Args) - sites.Arg0(dynamic, hasRecv, false)
	self := len(in.Args) - sites.Arg0(dynamic, hasRecv, true)
	sliceLast := plain > 0 && ir.LangOf(f.ID) == ir.LangGo && isSliceType(f.Locals[in.Args[len(in.Args)-1]].Type)
	note := func(s *argShape) {
		s.found = true
		s.plain, s.self = max(s.plain, plain), max(s.self, self)
		s.recv = s.recv || hasRecv
		s.sliceLast = s.sliceLast || sliceLast
		for _, n := range in.ArgNames {
			if n != "" {
				s.callNames[n] = true
			}
		}
	}
	a.each(c.Symbol, func(s *argShape) {
		note(s)
		s.exact = true
	})
	if string(c.Func) != c.Symbol {
		a.each(string(c.Func), note)
	}
}

// has reports whether the shape has the place. variadic is what the types say of the name (nil: they say nothing, and a
// slice at the end of a Go function is then taken as one that may be variadic).
func (s *argShape) has(p argPlace, variadic *bool) bool {
	if p.recv {
		return s.recv
	}
	if p.name != "" {
		return s.callNames[p.name] || !s.exact && s.declNames[p.name]
	}
	if p.vararg {
		if variadic != nil {
			return *variadic
		}
		return s.sliceLast
	}
	n := s.plain
	if p.selfFirst {
		n = s.self
	}
	if p.index < n {
		return true
	}
	if variadic != nil {
		return *variadic
	}
	return s.sliceLast
}

// typeFacts is what only the types of a Go program say of the names that the user's rows name an argument of: the IR does not
// say it, and the types are let go of when the rules are fitted. It is empty for a program that was not read from Go.
type typeFacts struct {
	// variadic says of a name that the types declare whether it is variadic.
	variadic map[string]bool
	// implementations are the methods that implement the interface method of a row of `match: implementations`.
	implementations map[string][]string
}

func typeFactsOf(prog model.GoProgram, sets []*model.RuleSet, user func(*model.RuleSet) bool) typeFacts {
	var want []*userRow
	for _, r := range judgedRows(sets, user) {
		if len(r.places) > 0 {
			want = append(want, r)
		}
	}
	out := typeFacts{variadic: map[string]bool{}, implementations: map[string][]string{}}
	if len(want) == 0 {
		return out
	}
	ix := sigcheck.NewIndex(prog.TypesPackages())
	for _, r := range want {
		if v, declared := ix.Variadic(r.symbol); declared {
			out.variadic[r.symbol] = v
		}
		if r.implementations {
			// a name that is not one of an interface method is told of by the expansion
			if impls, err := prog.Implementations(r.symbol); err == nil {
				out.implementations[r.symbol] = impls
			}
		}
	}
	return out
}

// namesOf are the names that say the arguments of the row: the one it writes, the one behind the aliases, and those of what
// implements it.
func (f typeFacts) namesOf(r *userRow, canon ir.TypeCanon) []string {
	names := []string{r.symbol, canon.CanonPath(r.symbol)}
	if r.implementations {
		names = append(names, f.implementations[r.symbol]...)
	}
	return names
}
