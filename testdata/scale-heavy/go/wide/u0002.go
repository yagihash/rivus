package main

func u10() {
	v := source(10)
	w := set_10(new_wide(), v)
	w = set_11(w, v)
	w = set_12(w, v)
	w = rebuild0(w)
	w = hop0(w)
	sink(20, get_10(w))
	sink(21, get_13(w))
}

func s_u10() {
	v := sourceString(10)
	w := s_set_10(s_new_wide(), v)
	w = s_set_11(w, v)
	w = s_set_12(w, v)
	w = s_rebuild0(w)
	w = s_hop0(w)
	sinkString(20, s_get_10(w))
	sinkString(21, s_get_13(w))
}

func u11() {
	v := source(11)
	w := set_11(new_wide(), v)
	w = set_12(w, v)
	w = set_13(w, v)
	w = rebuild0(w)
	w = hop0(w)
	sink(22, get_11(w))
	sink(23, get_14(w))
}

func s_u11() {
	v := sourceString(11)
	w := s_set_11(s_new_wide(), v)
	w = s_set_12(w, v)
	w = s_set_13(w, v)
	w = s_rebuild0(w)
	w = s_hop0(w)
	sinkString(22, s_get_11(w))
	sinkString(23, s_get_14(w))
}
