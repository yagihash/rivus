package sites

import (
	"maps"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/fingerprint"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// A sink inside a dependency is not one of the sites of the program (Enumerate): it is listed apart, and a finding of it
// is at the call of the project that goes into the dependency (AtCall). Nothing of this is used unless the analysis is
// told to (taint.DependencySinks).

// EnumerateDependencySinks lists the sinks in the functions of the dependencies. The calls of function values are those
// that Enumerate resolved. The header conditions of the writers are not read in the dependencies: a sink that a
// `not_when` of a header takes away is kept, and one that needs a header (`only_when`) is not.
func EnumerateDependencySinks(irsrc ir.Source, texts ir.Texts, rules *model.Rules) *Result {
	return enumerateIn(irsrc, texts, rules, nil, true)
}

// WithDependencySinks is res with the sites of deps added. res itself is not changed.
func (res *Result) WithDependencySinks(deps *Result) *Result {
	out := *res
	out.Sites = append(slices.Clip(res.Sites), deps.Sites...)
	out.ByIRInstr, out.ByIRParam, out.ByID = maps.Clone(res.ByIRInstr), maps.Clone(res.ByIRParam), maps.Clone(res.ByID)
	maps.Copy(out.ByIRInstr, deps.ByIRInstr)
	maps.Copy(out.ByIRParam, deps.ByIRParam)
	maps.Copy(out.ByID, deps.ByID)
	return &out
}

// Call is a call of the project that a sink inside a dependency is reached from.
type Call struct {
	Func string
	// Symbol is what the call names ("" for a call of a function value).
	Symbol string
	Pos    ir.Pos
	// Ordinal is the number of this call among the calls of Symbol in the function, from 1.
	Ordinal int
}

// AtCall is the site that stands at the call for the sink dep inside a dependency, with the rows of dep of the
// categories (some of dep.AllCategories, in their order, at least one). id tells it from every other site. The ID that the output gives is that of the call and the category: the sinks of one category
// inside one call are one site to a reader, whichever of them is reached.
func (res *Result) AtCall(texts ir.Texts, call Call, dep *Site, categories []string, id string) *Site {
	expr := fingerprint.Hash(texts.Expr(call.Pos))
	in, sym := res.ProjectRoot.Relative(call.Func), res.ProjectRoot.Relative(call.Symbol)
	parts := []string{in, RoleSink, sym, categories[0], "inside_dependency", itoa(call.Ordinal)}
	// sites of several categories are told apart by all of them: one that was left some of them is another site
	parts = append(parts, categories[1:]...)
	content := fingerprint.Hash(append(slices.Clip(parts), expr)...)
	out := &Site{
		ID: id, Public: fingerprint.IDPrefix + content, Inside: dep,
		Role: RoleSink, Kind: "call", Func: call.Func, Symbol: call.Symbol,
		Category: categories[0],
		Position: call.Pos.Position(), Snippet: texts.Snippet(call.Pos),
		Fingerprint: map[string]string{
			fingerprint.Structural: fingerprint.Hash(parts...),
			fingerprint.Content:    content,
			fingerprint.Expr:       expr,
			fingerprint.Body:       fingerprint.Hash(texts.Body(ir.FuncID(call.Func))),
		},
		Sink:  slices.DeleteFunc(slices.Clone(dep.Sink), func(k model.Sink) bool { return !slices.Contains(categories, k.Category) }),
		irpos: call.Pos,
	}
	out.Labels = acceptsOf(out.Sink)
	if len(categories) > 1 {
		out.Categories = categories
	}
	if out.Symbol == "" {
		out.Symbol = strings.TrimSpace(texts.Expr(call.Pos))
	}
	return out
}
