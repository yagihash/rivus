package taint

import (
	"github.com/yagihash/rivus/internal/sg"
)

// ownImplStandsForModel: the call is, for certain, to the impl of one of the project's own types (rustc resolved it: a static call whose
// function is `<T as Trait>::method`), and the trait's model says only that the argument comes out whole. That model is for the impls
// the code does not have (a type of std, a dependency, a type parameter), and for the code's own it says more than the body does:
// the clone of a struct whose `a` is a number and whose `b` is the source is, by the model, a source in `a` as well, and a body that
// builds each field from its own (a derived `clone` too: rustc writes its body) says that it is not. So the body is read alone.
//
// Only the methods that make a value of the same shape out of the receiver, whose models are the whole receiver into the result: the
// other models of traits (a sanitizer, a source, a sink, a `pure`) are kept beside the body (callBody).
func ownImplStandsForModel(ci *sg.Instr) bool {
	if !staticImplOfModelledTrait(ci) {
		return false
	}
	switch ci.Callee.Symbol {
	case "std::clone::Clone::clone", "std::ops::Deref::deref", "std::ops::DerefMut::deref_mut":
		return true
	}
	return false
}
