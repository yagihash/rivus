package main

func h0(w *W0) {
	w = hop0(w)
	sink(0, get_0(w))
}

func u0() {
	build0(h0)(set_0(new_wide(), source(0)))
}

func s_h0(w *s_W0) {
	w = s_hop0(w)
	sinkString(0, s_get_0(w))
}

func s_u0() {
	s_build0(s_h0)(s_set_0(s_new_wide(), sourceString(0)))
}

func h1(w *W0) {
	sink(1, get_2(w))
}

func u1() {
	build0(h1)(set_1(new_wide(), source(1)))
}

func s_h1(w *s_W0) {
	sinkString(1, s_get_2(w))
}

func s_u1() {
	s_build0(s_h1)(s_set_1(s_new_wide(), sourceString(1)))
}

func h2(w *W0) {
	w = hop0(w)
	sink(2, get_2(w))
}

func u2() {
	cbuild0(h2)(set_2(new_wide(), source(2)))
}

func s_h2(w *s_W0) {
	w = s_hop0(w)
	sinkString(2, s_get_2(w))
}

func s_u2() {
	s_cbuild0(s_h2)(s_set_2(s_new_wide(), sourceString(2)))
}

func h3(w *W0) {
	w = hop0(w)
	sink(3, get_3(w))
}

func u3() {
	build0(h3)(set_3(new_wide(), source(3)))
}

func s_h3(w *s_W0) {
	w = s_hop0(w)
	sinkString(3, s_get_3(w))
}

func s_u3() {
	s_build0(s_h3)(s_set_3(s_new_wide(), sourceString(3)))
}

func h4(w *W0) {
	sink(4, get_5(w))
}

func u4() {
	build0(h4)(set_4(new_wide(), source(4)))
}

func s_h4(w *s_W0) {
	sinkString(4, s_get_5(w))
}

func s_u4() {
	s_build0(s_h4)(s_set_4(s_new_wide(), sourceString(4)))
}
