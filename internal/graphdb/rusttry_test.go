package graphdb

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

func TestRustTry(t *testing.T) {
	t.Parallel()
	const resid = "<std::result::Result<u32, a::High> as std::ops::FromResidual<std::result::Result<!, a::Low>>>::from_residual"
	const from = "<a::High as std::convert::From<a::Low>>::from"
	checkRustImplicit(t, rustTry, []rustImplicitCase{
		{"? calls the From impl of the error type", rustProg(from), resid, []ir.FuncID{from}, false, true},
		{"? with no impl in the program says nothing", rustProg(), resid, nil, false, false},
		{"? with the same error type calls nothing", rustProg(), "<std::result::Result<u32, a::E> as std::ops::FromResidual<std::result::Result<!, a::E>>>::from_residual", nil, false, false},
		{"? with an impl written for the type's parameters is not sure which instance", rustProg("<a::High<T> as std::convert::From<T>>::from"),
			"<std::result::Result<u32, a::High<i64>> as std::ops::FromResidual<std::result::Result<!, i64>>>::from_residual", nil, true, true},
		{"? on an Option is std's", rustProg(from), "<std::option::Option<u32> as std::ops::FromResidual<std::option::Option<std::convert::Infallible>>>::from_residual", nil, false, false},
		{"a call of something else", rustProg(from), "a::f", nil, false, false},
	})
}

func TestRustVecFromElem(t *testing.T) {
	t.Parallel()
	const clone = "<a::P as std::clone::Clone>::clone"
	checkRustImplicit(t, rustVecFromElem, []rustImplicitCase{
		{"vec! calls clone", rustProg(clone), "std::vec::from_elem_global::<a::P>", []ir.FuncID{clone}, false, true},
		{"vec! of a type with no Clone impl in the program", rustProg(), "std::vec::from_elem::<i32>", nil, false, false},
		{"a call of something else", rustProg(clone), "std::vec::from_elem_global_x::<a::P>", nil, false, false},
	})
}
