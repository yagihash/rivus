package graphdb

import "testing"

func TestRustTryFrom(t *testing.T) {
	t.Parallel()
	const from = "<a::High as std::convert::From<a::Low>>::from"
	const call = "<std::result::Result<u32, a::High> as std::ops::FromResidual<std::result::Result<!, a::Low>>>::from_residual"
	checkRustImplicit(t, rustTryFrom, []rustImplicitCase{
		{"the From impl of the program may be reached", rustProg(from), call, nil, true, true},
		{"an impl written for the type's parameters", rustProg("<a::High<T> as std::convert::From<a::Low>>::from"), "<std::result::Result<u32, a::High<i64>> as std::ops::FromResidual<std::result::Result<!, a::Low>>>::from_residual", nil, true, true},
		{"no From impl in the program (a std conversion)", rustProg(), call, nil, false, false},
		{"the identity conversion", rustProg(from), "<std::result::Result<u32, a::Low> as std::ops::FromResidual<std::result::Result<!, a::Low>>>::from_residual", nil, false, false},
		{"an Option has no conversion", rustProg(from), "<std::option::Option<u32> as std::ops::FromResidual<std::option::Option<!>>>::from_residual", nil, false, false},
		{"a call of something else", rustProg(from), "a::f", nil, false, false},
	})
}

func TestRustClosureConsumer(t *testing.T) {
	t.Parallel()
	const adapter = "<std::iter::Filter<std::iter::Map<std::slice::Iter<'_, i32>, {closure@f.rs:10:25: 10:28}>, {closure@f.rs:15:30: 15:33}> as std::iter::Iterator>::"
	checkRustImplicit(t, rustClosureConsumer, []rustImplicitCase{
		{"count runs the closures of its adapters", rustProg(), adapter + "count", nil, true, true},
		{"collect too", rustProg(), adapter + "collect::<std::vec::Vec<i32>>", nil, true, true},
		{"filter only builds an adapter", rustProg(), "<std::iter::Map<std::slice::Iter<'_, i32>, {closure@f.rs:10:25: 10:28}> as std::iter::Iterator>::filter::<{closure@f.rs:15:30: 15:33}>", nil, false, false},
		{"size_hint reads no element", rustProg(), adapter + "size_hint", nil, false, false},
		{"try_find runs the closure (nightly)", rustProg(), adapter + "try_find::<{closure@f.rs:27:28: 27:36}, std::option::Option<bool>>", nil, true, true},
		{"next_chunk pulls elements (nightly)", rustProg(), adapter + "next_chunk::<2>", nil, true, true},
		{"DoubleEndedIterator methods are not read (next_back)", rustProg(), "<std::iter::Map<std::slice::Iter<'_, i32>, {closure@f.rs:10:25: 10:28}> as std::iter::DoubleEndedIterator>::next_back", nil, false, false},
		{"fold calls its closure", rustProg(), "<std::slice::Iter<'_, i32> as std::iter::Iterator>::fold::<i32, {closure@f.rs:27:28: 27:36}>", nil, true, true},
		{"an iterator that holds no closure", rustProg(), "<std::slice::Iter<'_, i32> as std::iter::Iterator>::count", nil, false, false},
		{"a call of something else", rustProg(), "a::f", nil, false, false},
	})
}
