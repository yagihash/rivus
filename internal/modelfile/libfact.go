package modelfile

import (
	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
)

// Fact is one item of `facts`, what a bundled file knows of a library besides what its rows say: *TypeFact,
// *FunctionFact or *PackageFact.
type Fact interface{ factLine() int }

// TypeFact says that what is written to a writer of the type goes nowhere else.
type TypeFact struct {
	Line        int
	Type        string
	KeepsWrites bool // always true: there is no other fact about a type
}

// FunctionFact says where what a function's calls of methods of its operands return goes.
type FunctionFact struct {
	Line               int
	Function           string
	OperandMethodsTo   Position // the result, or an argument or its content
	OnlyOperandMethods bool     // the result holds nothing of the operand itself
}

// PackageFact says that the functions of a package recover the panic of the methods that they call.
type PackageFact struct {
	Line           int
	Package        string
	RecoversPanics bool // always true: there is no other fact about a package
}

func (f *TypeFact) factLine() int     { return f.Line }
func (f *FunctionFact) factLine() int { return f.Line }
func (f *PackageFact) factLine() int  { return f.Line }

func (r *reader) facts(v *yaml.Node) []Fact {
	var out []Fact
	seen := map[string]bool{}
	for _, n := range r.list(v, "facts", true) {
		o, ok := r.object(n, "a fact")
		if !ok {
			continue
		}
		var kinds []string
		for _, k := range []string{"function", "type", "package"} {
			if _, ok := o.vals[k]; ok {
				kinds = append(kinds, k)
			}
		}
		if len(kinds) != 1 {
			r.errorf(CodeMissingField, n, "give each fact one of function, type or package", "a fact has %d of function, type and package", len(kinds))
			continue
		}
		name, nn := o.needText(kinds[0])
		var f Fact
		switch kinds[0] {
		case "type":
			f = &TypeFact{Line: n.Line, Type: name, KeepsWrites: r.holds(o, "keeps_writes")}
		case "package":
			f = &PackageFact{Line: n.Line, Package: name, RecoversPanics: r.holds(o, "recovers_panics")}
		case "function":
			x := &FunctionFact{Line: n.Line, Function: name, OnlyOperandMethods: o.flag("only_operand_methods")}
			if p := r.operandMethodsTo(o.need("operand_methods_to")); p != nil {
				x.OperandMethodsTo = *p
			}
			f = x
		}
		o.done()
		if nn == nil {
			continue
		}
		if seen[kinds[0]+" "+name] {
			r.errorf(CodeDuplicateRow, n, "keep one of the two", "two facts are about the %s %q", kinds[0], name)
			continue
		}
		seen[kinds[0]+" "+name] = true
		out = append(out, f)
	}
	return out
}

// holds reads the flag that a fact is written with: it has to be there and true, or the line says nothing.
func (r *reader) holds(o *object, key string) bool {
	v := o.need(key)
	if v == nil {
		return false
	}
	ok := o.flag(key)
	if !ok && v.Tag == "!!bool" {
		r.errorf(CodeValue, v, "write true, or take the line out", "%q cannot be false", key)
	}
	return ok
}

// operandMethodsTo reads where what the methods return goes: a whole result or argument, or the content of one.
func (r *reader) operandMethodsTo(n *yaml.Node) *Position {
	p := r.position(n, "operand_methods_to", slotTo)
	if p == nil {
		return nil
	}
	to, err := model.ParseDest(p.Text)
	if err != nil || to.Part != "" || (to.Kind != model.SelResult && to.Kind != model.SelArg) {
		r.errorf(CodePosition, n, "write result, argN or argN.content", "operand_methods_to %q: not where what a method returns can go", p.Text)
		return nil
	}
	return p
}
