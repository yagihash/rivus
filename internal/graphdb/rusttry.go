package graphdb

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// rustTry is `?` on a Result: it calls `FromResidual::from_residual` (`<Result<T, E> as FromResidual<Result<!, E0>>>::from_residual`), whose body
// calls `<E as From<E0>>::from` of the error type that the function returns. The same error type calls nothing of the program (`From<T> for T`
// is std's).
func rustTry(in *sg.Instr) (ids []ir.FuncID, unknown, ok bool) {
	id, prog, ok := rustCallOf(in)
	if !ok || !strings.HasPrefix(id, "<") || !strings.HasSuffix(id, ">::from_residual") {
		return nil, false, false
	}
	self, tr, found := splitImplHead(strings.TrimSuffix(id, "::from_residual"))
	if !found || typeHead(self) != "std::result::Result" || typeHead(tr) != "std::ops::FromResidual" {
		return nil, false, false
	}
	trArgs := typeArgs(tr)
	if len(trArgs) != 1 {
		return nil, false, false
	}
	selfArgs, residualArgs := typeArgs(self), typeArgs(trArgs[0])
	if len(selfArgs) != 2 || len(residualArgs) != 2 || selfArgs[1] == residualArgs[1] {
		return nil, false, false
	}
	return rustImplMethod(prog, selfArgs[1], "std::convert::From<"+residualArgs[1]+">", "from")
}
