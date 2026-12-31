package sites

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
	"github.com/yagihash/rivus/internal/model"
)

// A sink at a return (model.Sink.OnReturn) is about the function that is assigned to a field: what that function leaves
// at a place of its parameters is used by who calls it after it returns (net/http/httputil.ReverseProxy.Director). The
// site is in the assigned function, not at the assignment.

// KindExit is the kind of a sink site that is what a function holds when it returns.
const KindExit = "func_exit"

// ExitInstr is the instruction of the site of a sink at a return (IRRef.Instr, in block 0): it is of every return of
// the function, not of one instruction.
const ExitInstr = -1

// ExitUnresolvedPrefix starts the detail of the unresolved_callee note of an assignment to a field that has a sink at a
// return, whose assigned function was not found.
const ExitUnresolvedPrefix = "exit_sink_unresolved:"

// CheckExitFields refuses, with its line, a sink at a return whose path goes through a field (exitTargets meets an
// assignment by the type that declares the field, so no other path would ever be met), whose field is not of a function
// type, or whose parameter that function type does not have. A type that the program does not list (none, or a generic
// or function-local one) tells nothing: a path through a field below it is in summary.unmatched_rules. place is how the
// place of a sink (model.Sink.Where) is written in the error.
func CheckExitFields(rules *model.Rules, prog *ir.Program, place func(string) string) error {
	if len(rules.ExitSinks) == 0 {
		return nil
	}
	canon := prog.CanonType()
	decls := ir.Declarations{}
	for _, list := range [][]ir.TypeInfo{prog.Types, prog.LibraryTypes} {
		for i := range list {
			decls[string(list[i].ID)] = &list[i]
		}
	}
	var out []error
	for _, path := range slices.Sorted(maps.Keys(rules.ExitSinks)) {
		for _, id := range slices.Sorted(maps.Keys(decls)) {
			i, ok := TypeHead(path, TypeKey(canon.Canon(id)), canon)
			if !ok {
				continue
			}
			name := path[i+1:]
			if strings.Contains(name, ".") {
				for _, s := range rules.ExitSinks[path] {
					out = append(out, fmt.Errorf("%s: `on: return`: %s goes through a field: name the type that declares the function's field, and that field", place(s.Where), path))
				}
				continue
			}
			field := decls.Info(strings.TrimPrefix(canon.Canon(id), "*"), name)
			if field == nil {
				continue // a name that the type does not declare is told in summary.unmatched_rules
			}
			for _, s := range rules.ExitSinks[path] {
				if field.Func == nil {
					out = append(out, fmt.Errorf("%s: `on: return`: %s is not a field of a function type (%s)", place(s.Where), path, field.Type))
					continue
				}
				for _, a := range exitArgs(s) {
					if a >= field.Func.Params {
						out = append(out, fmt.Errorf("%s: `on: return`: the function of %s takes %d parameter(s), so there is no arg%d", place(s.Where), path, field.Func.Params, a))
					}
				}
			}
		}
	}
	slices.SortFunc(out, func(a, b error) int { return strings.Compare(a.Error(), b.Error()) })
	out = slices.CompactFunc(out, func(a, b error) bool { return a.Error() == b.Error() })
	return errors.Join(out...)
}

// exitArgs are the parameters that the sink reads.
func exitArgs(s model.Sink) []int {
	out := slices.Clone(s.Args)
	for _, p := range s.Parts {
		if p.Arg != nil {
			out = append(out, *p.Arg)
		}
	}
	return out
}

// exitTargets finds, for every assignment to a field that has a sink at a return, the functions that are assigned. They
// are found as the functions that callback_param sources are given to are (callerWalk.functionsOf). One that is not
// found is noted at the assignment.
func exitTargets(irsrc ir.Source, rules *model.Rules, res *Result) map[ir.FuncID][]model.Sink {
	if len(rules.ExitSinks) == 0 {
		return nil
	}
	canon := res.Canon
	paths := slices.Sorted(maps.Keys(rules.ExitSinks))
	out := map[ir.FuncID][]model.Sink{}
	w := &callerWalk{src: irsrc, res: res, forms: map[ir.FuncID]*readFunc{}}
	ir.WalkProject(irsrc, func(_ ir.Ref, fn *ir.Func) bool {
		var form *irssa.Form
		for bi, b := range fn.Blocks {
			for ii, in := range b.Instrs {
				if in.Op != ir.OpFieldStore || len(in.Args) != 2 {
					continue
				}
				key := InstrFieldKey(canon, fn, &in)
				for _, path := range paths {
					if key == "" || !model.MatchMajor(path, key) && CanonFieldKey(canon, path) != key {
						continue
					}
					if form == nil {
						form, _ = irssa.Build(fn)
					}
					at := IRInstr{fn.ID, bi, ii}
					if form == nil {
						res.noteExit(at, path, "not known")
						continue
					}
					value := form.Operand(bi, ii, 1)
					if isConstantRef(form, value, 0) {
						continue // nil: nothing is assigned
					}
					ids, why := w.functionsOf(fn, form, value, 0, map[paramKey]bool{})
					if why != "" {
						res.noteExit(at, path, why)
					}
					for _, id := range ids {
						if ref, ok := irsrc.Lookup(id); !ok || irsrc.Head(ref.Seq).Dep {
							res.noteExit(at, path, "a function that is not of the project")
							continue
						}
						for _, s := range rules.ExitSinks[path] {
							// the same function may be assigned twice; two sinks that read other places of it are both kept
							if !slices.ContainsFunc(out[id], func(o model.Sink) bool { return reflect.DeepEqual(o, s) }) {
								out[id] = append(out[id], s)
							}
						}
					}
				}
			}
		}
		return true
	})
	return out
}

// noteExit records an assignment whose function was not found (the first reason stays).
func (res *Result) noteExit(k IRInstr, path, why string) {
	if res.UnresolvedExits == nil {
		res.UnresolvedExits = map[IRInstr]string{}
	}
	if _, ok := res.UnresolvedExits[k]; !ok {
		res.UnresolvedExits[k] = fmt.Sprintf(ExitUnresolvedPrefix+" the value assigned to %s is %s: what it leaves when it returns is not checked", path, why)
	}
}

// exitSites are the sites of the sinks at the returns of fn: one for each field, category and set of labels.
func exitSites(sinks []model.Sink, ref ir.Ref, fn *ir.Func) []*Site {
	var out []*Site
	byKey := map[string]*Site{}
	for _, s := range sinks {
		key := s.Symbol + "\x00" + s.Category + "\x00" + strings.Join(acceptsOf([]model.Sink{s}), "\x00")
		site := byKey[key]
		if site == nil {
			site = &Site{Role: RoleSink, Kind: KindExit, Symbol: s.Symbol, Category: s.Category, Labels: acceptsOf([]model.Sink{s}),
				IR: &IRRef{Func: ref, Instr: ExitInstr, Param: -1}, irpos: fn.Pos, ExitParams: callbackParamIndexes(fn)}
			byKey[key] = site
			out = append(out, site)
		}
		site.Sink = append(site.Sink, s)
	}
	return out
}
