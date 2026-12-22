package main

func h10(w *W0) {
	sink(10, get_11(w))
}

func u10() {
	build0(h10)(set_10(new_wide(), source(10)))
}

func s_h10(w *s_W0) {
	sinkString(10, s_get_11(w))
}

func s_u10() {
	s_build0(s_h10)(s_set_10(s_new_wide(), sourceString(10)))
}

func h11(w *W0) {
	w = hop0(w)
	sink(11, get_11(w))
}

func u11() {
	cbuild0(h11)(set_11(new_wide(), source(11)))
}

func s_h11(w *s_W0) {
	w = s_hop0(w)
	sinkString(11, s_get_11(w))
}

func s_u11() {
	s_cbuild0(s_h11)(s_set_11(s_new_wide(), sourceString(11)))
}
