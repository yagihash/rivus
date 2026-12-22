package main

func u5() {
	v := source(5)
	w := set_5(new_wide(), v)
	w = set_6(w, v)
	w = set_7(w, v)
	w = rebuild0(w)
	w = hop0(w)
	sink(10, get_5(w))
	sink(11, get_8(w))
}

func s_u5() {
	v := sourceString(5)
	w := s_set_5(s_new_wide(), v)
	w = s_set_6(w, v)
	w = s_set_7(w, v)
	w = s_rebuild0(w)
	w = s_hop0(w)
	sinkString(10, s_get_5(w))
	sinkString(11, s_get_8(w))
}

func u6() {
	v := source(6)
	w := set_6(new_wide(), v)
	w = set_7(w, v)
	w = set_8(w, v)
	w = rebuild0(w)
	w = hop0(w)
	sink(12, get_6(w))
	sink(13, get_9(w))
}

func s_u6() {
	v := sourceString(6)
	w := s_set_6(s_new_wide(), v)
	w = s_set_7(w, v)
	w = s_set_8(w, v)
	w = s_rebuild0(w)
	w = s_hop0(w)
	sinkString(12, s_get_6(w))
	sinkString(13, s_get_9(w))
}

func u7() {
	v := source(7)
	w := set_7(new_wide(), v)
	w = set_8(w, v)
	w = set_9(w, v)
	w = rebuild0(w)
	w = hop0(w)
	sink(14, get_7(w))
	sink(15, get_10(w))
}

func s_u7() {
	v := sourceString(7)
	w := s_set_7(s_new_wide(), v)
	w = s_set_8(w, v)
	w = s_set_9(w, v)
	w = s_rebuild0(w)
	w = s_hop0(w)
	sinkString(14, s_get_7(w))
	sinkString(15, s_get_10(w))
}

func u8() {
	v := source(8)
	w := set_8(new_wide(), v)
	w = set_9(w, v)
	w = set_10(w, v)
	w = rebuild0(w)
	w = hop0(w)
	sink(16, get_8(w))
	sink(17, get_11(w))
}

func s_u8() {
	v := sourceString(8)
	w := s_set_8(s_new_wide(), v)
	w = s_set_9(w, v)
	w = s_set_10(w, v)
	w = s_rebuild0(w)
	w = s_hop0(w)
	sinkString(16, s_get_8(w))
	sinkString(17, s_get_11(w))
}

func u9() {
	v := source(9)
	w := set_9(new_wide(), v)
	w = set_10(w, v)
	w = set_11(w, v)
	w = rebuild0(w)
	w = hop0(w)
	sink(18, get_9(w))
	sink(19, get_12(w))
}

func s_u9() {
	v := sourceString(9)
	w := s_set_9(s_new_wide(), v)
	w = s_set_10(w, v)
	w = s_set_11(w, v)
	w = s_rebuild0(w)
	w = s_hop0(w)
	sinkString(18, s_get_9(w))
	sinkString(19, s_get_12(w))
}
