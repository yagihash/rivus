package main

func h0(r int) {
	sink(0, r)
}

func u0() {
	build0(h0)(source(0))
}

func s_h0(r string) {
	sinkString(0, r)
}

func s_u0() {
	s_build0(s_h0)(sourceString(0))
}

func h1(_ int) {
	sink(1, 1)
}

func u1() {
	build0(h1)(source(1))
}

func s_h1(_ string) {
	sinkString(1, "a")
}

func s_u1() {
	s_build0(s_h1)(sourceString(1))
}

func h2(r int) {
	sink(2, r)
}

func u2() {
	cbuild0(h2)(source(2))
}

func s_h2(r string) {
	sinkString(2, r)
}

func s_u2() {
	s_cbuild0(s_h2)(sourceString(2))
}

func h3(r int) {
	sink(3, r)
}

func u3() {
	build0(h3)(source(3))
}

func s_h3(r string) {
	sinkString(3, r)
}

func s_u3() {
	s_build0(s_h3)(sourceString(3))
}

func h4(_ int) {
	sink(4, 1)
}

func u4() {
	build0(h4)(source(4))
}

func s_h4(_ string) {
	sinkString(4, "a")
}

func s_u4() {
	s_build0(s_h4)(sourceString(4))
}
