package goir

import (
	"go/types"
	"slices"

	"golang.org/x/tools/go/packages"

	"github.com/yagihash/rivus/internal/ir"
)

// markModuleOnly sets ir.TypeInfo.ModuleOnly on the types declared under internal/ of a module that is read as a whole
// and that no package which can be imported from outside gives a way to: a value of another one of them may reach the
// code that uses the module (an alias, a result, a field, a parameter of a function it passes), which then writes its
// fields. The packages must be all that was asked for, not only those with functions: one may hold nothing but an alias.
func markModuleOnly(infos []ir.TypeInfo, initial []*packages.Package, whole []string) {
	handed := newReachSet()
	handed.exportedOnly, handed.written = true, true
	candidates := map[string]bool{}
	for _, pkg := range initial {
		if pkg.Types == nil || pkg.Module == nil || !slices.Contains(whole, pkg.Module.Path) {
			continue
		}
		internal := ir.UnderInternal(pkg.Module.Path, pkg.PkgPath)
		sc := pkg.Types.Scope()
		for _, n := range sc.Names() {
			obj := sc.Lookup(n)
			switch tn, isType := obj.(*types.TypeName); {
			case internal:
				if isType && !tn.IsAlias() {
					candidates[typeString(tn.Type())] = true
				}
			case pkg.Name != "main" && obj.Exported():
				handed.reach(obj.Type())
			}
		}
	}
	for i := range infos {
		id := string(infos[i].ID)
		infos[i].ModuleOnly = candidates[id] && !handed.structs[id]
	}
}
