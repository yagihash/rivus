package modelfile

import (
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
)

// Fact is one item of `facts`, what a bundled file knows of a library besides what its rows say: *TypeFact,
// *FunctionFact, *RunsFact, *RoleFact, *ConfigReadFact, *GlobalFact or *PackageFact.
type Fact interface{ factLine() int }

// TypeFact says how what is written to a writer of the type is held. One of the two is true.
type TypeFact struct {
	Line        int
	Type        string
	KeepsWrites bool // what is written to it goes nowhere else
	// HoldsWritesAsContent says that what is written to it is its content only, which its own rows read back.
	HoldsWritesAsContent bool
}

// FunctionFact says where what a function's calls of methods of its operands return goes.
type FunctionFact struct {
	Line               int
	Function           string
	OperandMethodsTo   Position // the result, or an argument or its content
	OnlyOperandMethods bool     // the result holds nothing of the operand itself
}

// RunsFact says that a call of the function runs code that no call of the project names.
type RunsFact struct {
	Line int
	model.RunsRow
}

// RoleFact says which part of a family of functions the function plays.
type RoleFact struct {
	Line int
	model.RoleRow
}

// ConfigReadFact says that what the function returns is a setting of the project.
type ConfigReadFact struct {
	Line     int
	Function string
	// Signature is that of the entry that says `reads_config` (FunctionRow.Signature).
	Signature string
	// Alone is the line of the entry where it says nothing else, and so makes no row that would carry the signature
	// (0: a row does).
	Alone int
}

// GlobalFact says what a package variable of a library holds for the code that reads it.
type GlobalFact struct {
	Line   int
	Global string
	Holds  string // nothing or everything
}

// PackageFact says that the functions of a package recover the panic of the methods that they call.
type PackageFact struct {
	Line           int
	Package        string
	RecoversPanics bool // always true: there is no other fact about a package
}

func (f *TypeFact) factLine() int       { return f.Line }
func (f *FunctionFact) factLine() int   { return f.Line }
func (f *RunsFact) factLine() int       { return f.Line }
func (f *RoleFact) factLine() int       { return f.Line }
func (f *ConfigReadFact) factLine() int { return f.Line }
func (f *GlobalFact) factLine() int     { return f.Line }
func (f *PackageFact) factLine() int    { return f.Line }

// The keys that say which fact about a function or a type an item is. An item has one of them: a function or a type with
// two facts has two items.
var factSorts = map[string][]string{
	"function": {"operand_methods_to", "runs", "role", "reads_config"},
	"type":     {"keeps_writes", "holds_writes_as_content"},
}

func (r *reader) facts(v *yaml.Node) []Fact {
	var out []Fact
	seen := map[string]bool{}
	for _, n := range r.list(v, "facts", true) {
		o, ok := r.object(n, "a fact")
		if !ok {
			continue
		}
		kinds := present(o, "function", "type", "package", "global")
		if len(kinds) != 1 {
			r.errorf(CodeMissingField, n, "give each fact one of function, type, package or global", "a fact has %d of function, type, package and global", len(kinds))
			continue
		}
		kind := kinds[0]
		sort := ""
		if sorts := factSorts[kind]; sorts != nil {
			said := present(o, sorts...)
			switch len(said) {
			case 1:
				sort = said[0]
			case 0:
				r.errorf(CodeMissingField, n, "add one of "+strings.Join(sorts, ", "), "a fact about a %s says nothing about it", kind)
				continue
			default:
				r.errorf(CodeKeyConflict, n, "write one item for each fact", "one item says %s", strings.Join(said, " and "))
				continue
			}
		}
		before := len(r.errs)
		name, nn := o.needText(kind, factNames(kind))
		if nn != nil && (kind == "function" || kind == "global") {
			r.checkMajorWildcard(nn, name, kind)
		}
		var f Fact
		which := sort // what two items of one name may not both be
		switch {
		case kind == "package":
			f = &PackageFact{Line: n.Line, Package: name, RecoversPanics: r.holds(o, "recovers_panics")}
		case kind == "global":
			f = &GlobalFact{Line: n.Line, Global: name, Holds: r.oneOf(o.need("holds"), "holds", kindWord, model.HoldsNothing, model.HoldsEverything)}
		case sort == "keeps_writes":
			f = &TypeFact{Line: n.Line, Type: name, KeepsWrites: r.holds(o, sort)}
		case sort == "holds_writes_as_content":
			f = &TypeFact{Line: n.Line, Type: name, HoldsWritesAsContent: r.holds(o, sort)}
		case sort == "reads_config":
			r.holds(o, sort)
			f = &ConfigReadFact{Line: n.Line, Function: name}
		case sort == "runs":
			x := &RunsFact{Line: n.Line, RunsRow: r.runs(o, name)}
			// a function may run code in more than one way
			which += " " + x.Runs
			f = x
		case sort == "role":
			x := &RoleFact{Line: n.Line, RoleRow: model.RoleRow{Symbol: name, SyncArg: o.text("sync_arg", kindFree)}}
			x.Role = r.oneOf(o.get(sort), sort, kindWord, model.RoleControllerNew, model.RoleControllerAdd, model.RoleStreamListen,
				model.RoleSubscriptionPause, model.RoleSubscriptionReplace)
			if v := o.get("order_args"); v != nil {
				x.OrderArgs = r.strings(v, "order_args", kindFree)
			}
			if len(r.errs) == before {
				if err := model.ValidateRole(x.RoleRow, "row"); err != nil {
					r.conflict(n, err)
				}
			}
			f = x
		default:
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
		key := kind + " " + which + " " + name
		if seen[key] {
			r.errorf(CodeDuplicateRow, n, "keep one of the two", "two facts say the same sort of thing about the %s %q", kind, name)
			continue
		}
		seen[key] = true
		out = append(out, f)
	}
	return out
}

// checkMajorWildcard reports a `/v*` of the name of a fact that is not at a major version of a module path.
func (r *reader) checkMajorWildcard(n *yaml.Node, name, kind string) {
	if err := model.CheckMajorWildcard(name, kind); err != nil {
		r.errorf(CodeValue, n, "write `/v*` only for the major version in a module path", "%s", err)
	}
}

// present are those of keys that o has.
func present(o *object, keys ...string) []string {
	return slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return o.vals[k] == nil })
}

// runs reads the keys of a runs fact. Which of them a kind takes is model.ValidateRuns.
func (r *reader) runs(o *object, function string) model.RunsRow {
	before := len(r.errs)
	row := model.RunsRow{Symbol: function}
	row.Runs = r.oneOf(o.get("runs"), "runs", kindWord, model.RunsReceiver, model.RunsOperands, model.RunsChain, model.RunsMethods,
		model.RunsTypeImpl, model.RunsConvertsError, model.RunsHeldClosures, model.RunsGivenClosures)
	if p := r.position(o.get("at"), "at", slotFunctionAt); p != nil {
		row.At = p.Text
	}
	if p := r.position(o.get("format"), "format", slotFunctionAt); p != nil {
		row.Format = p.Text
	}
	if v := o.get("methods"); v != nil {
		row.Methods = r.strings(v, "methods", kindMethodName)
	}
	row.Trait = o.text("trait", kindType)
	row.Method = o.text("method", kindMethodName)
	if len(r.errs) == before {
		if err := model.ValidateRuns(row, "row"); err != nil {
			r.conflict(o.node, err)
		}
	}
	return row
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
	if err != nil || to.Part != "" || to.FieldPath() != nil || (to.Kind != model.SelResult && to.Kind != model.SelArg) {
		r.errorf(CodePosition, n, "write result, argN or argN.content", "operand_methods_to %q: not where what a method returns can go", p.Text)
		return nil
	}
	return p
}

// factNames is what the key that names a fact names.
func factNames(key string) valueKind {
	switch key {
	case "type":
		return kindType
	case "package":
		return kindPackage
	}
	return kindSymbol
}
