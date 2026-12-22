package main

func h5(w *W0) {
	w = hop0(w)
	sink(5, get_5(w))
}

func u5() {
	cbuild0(h5)(set_5(new_wide(), source(5)))
}

func s_h5(w *s_W0) {
	w = s_hop0(w)
	sinkString(5, s_get_5(w))
}

func s_u5() {
	s_cbuild0(s_h5)(s_set_5(s_new_wide(), sourceString(5)))
}

func h6(w *W0) {
	w = hop0(w)
	sink(6, get_6(w))
}

func u6() {
	build0(h6)(set_6(new_wide(), source(6)))
}

func s_h6(w *s_W0) {
	w = s_hop0(w)
	sinkString(6, s_get_6(w))
}

func s_u6() {
	s_build0(s_h6)(s_set_6(s_new_wide(), sourceString(6)))
}

func h7(w *W0) {
	sink(7, get_8(w))
}

func u7() {
	build0(h7)(set_7(new_wide(), source(7)))
}

func s_h7(w *s_W0) {
	sinkString(7, s_get_8(w))
}

func s_u7() {
	s_build0(s_h7)(s_set_7(s_new_wide(), sourceString(7)))
}

func h8(w *W0) {
	w = hop0(w)
	sink(8, get_8(w))
}

func u8() {
	cbuild0(h8)(set_8(new_wide(), source(8)))
}

func s_h8(w *s_W0) {
	w = s_hop0(w)
	sinkString(8, s_get_8(w))
}

func s_u8() {
	s_cbuild0(s_h8)(s_set_8(s_new_wide(), sourceString(8)))
}

func h9(w *W0) {
	w = hop0(w)
	sink(9, get_9(w))
}

func u9() {
	build0(h9)(set_9(new_wide(), source(9)))
}

func s_h9(w *s_W0) {
	w = s_hop0(w)
	sinkString(9, s_get_9(w))
}

func s_u9() {
	s_build0(s_h9)(s_set_9(s_new_wide(), sourceString(9)))
}
