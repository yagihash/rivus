package main

func h5(r int) {
	sink(5, r)
}

func u5() {
	cbuild0(h5)(source(5))
}

func s_h5(r string) {
	sinkString(5, r)
}

func s_u5() {
	s_cbuild0(s_h5)(sourceString(5))
}

func h6(r int) {
	sink(6, r)
}

func u6() {
	build0(h6)(source(6))
}

func s_h6(r string) {
	sinkString(6, r)
}

func s_u6() {
	s_build0(s_h6)(sourceString(6))
}

func h7(_ int) {
	sink(7, 1)
}

func u7() {
	build0(h7)(source(7))
}

func s_h7(_ string) {
	sinkString(7, "a")
}

func s_u7() {
	s_build0(s_h7)(sourceString(7))
}

func h8(r int) {
	sink(8, r)
}

func u8() {
	cbuild0(h8)(source(8))
}

func s_h8(r string) {
	sinkString(8, r)
}

func s_u8() {
	s_cbuild0(s_h8)(sourceString(8))
}

func h9(r int) {
	sink(9, r)
}

func u9() {
	build0(h9)(source(9))
}

func s_h9(r string) {
	sinkString(9, r)
}

func s_u9() {
	s_build0(s_h9)(sourceString(9))
}
