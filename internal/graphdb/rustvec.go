package graphdb

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// rustVecFromElem is `vec![x; n]`: it calls std's `from_elem::<T>`, whose body clones `x` with `<T as Clone>::clone`.
func rustVecFromElem(in *sg.Instr) (ids []ir.FuncID, unknown, ok bool) {
	id, prog, ok := rustCallOf(in)
	if !ok {
		return nil, false, false
	}
	// The two are tried by their whole path (rustFnTypeArg wants `::<` right after it), so that `from_elem` does not take `from_elem_global`.
	typ, ok := rustFnTypeArg(id, "std::vec::from_elem_global")
	if !ok {
		if typ, ok = rustFnTypeArg(id, "std::vec::from_elem"); !ok {
			return nil, false, false
		}
	}
	return rustImplMethod(prog, typ, "std::clone::Clone", "clone")
}
