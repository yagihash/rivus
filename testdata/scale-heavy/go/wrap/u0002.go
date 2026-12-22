package main

func h10(_ int) {
	sink(10, 1)
}

func u10() {
	build0(h10)(source(10))
}

func s_h10(_ string) {
	sinkString(10, "a")
}

func s_u10() {
	s_build0(s_h10)(sourceString(10))
}

func h11(r int) {
	sink(11, r)
}

func u11() {
	cbuild0(h11)(source(11))
}

func s_h11(r string) {
	sinkString(11, r)
}

func s_u11() {
	s_cbuild0(s_h11)(sourceString(11))
}
