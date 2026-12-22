package main

func u0() {
	v := source(0)
	w := set_0(new_wide(), v)
	w = set_1(w, v)
	w = set_2(w, v)
	w = rebuild0(w)
	w = hop0(w)
	sink(0, get_0(w))
	sink(1, get_3(w))
}

func s_u0() {
	v := sourceString(0)
	w := s_set_0(s_new_wide(), v)
	w = s_set_1(w, v)
	w = s_set_2(w, v)
	w = s_rebuild0(w)
	w = s_hop0(w)
	sinkString(0, s_get_0(w))
	sinkString(1, s_get_3(w))
}

func u1() {
	v := source(1)
	w := set_1(new_wide(), v)
	w = set_2(w, v)
	w = set_3(w, v)
	w = rebuild0(w)
	w = hop0(w)
	sink(2, get_1(w))
	sink(3, get_4(w))
}

func s_u1() {
	v := sourceString(1)
	w := s_set_1(s_new_wide(), v)
	w = s_set_2(w, v)
	w = s_set_3(w, v)
	w = s_rebuild0(w)
	w = s_hop0(w)
	sinkString(2, s_get_1(w))
	sinkString(3, s_get_4(w))
}

func u2() {
	v := source(2)
	w := set_2(new_wide(), v)
	w = set_3(w, v)
	w = set_4(w, v)
	w = rebuild0(w)
	w = hop0(w)
	sink(4, get_2(w))
	sink(5, get_5(w))
}

func s_u2() {
	v := sourceString(2)
	w := s_set_2(s_new_wide(), v)
	w = s_set_3(w, v)
	w = s_set_4(w, v)
	w = s_rebuild0(w)
	w = s_hop0(w)
	sinkString(4, s_get_2(w))
	sinkString(5, s_get_5(w))
}

func u3() {
	v := source(3)
	w := set_3(new_wide(), v)
	w = set_4(w, v)
	w = set_5(w, v)
	w = rebuild0(w)
	w = hop0(w)
	sink(6, get_3(w))
	sink(7, get_6(w))
}

func s_u3() {
	v := sourceString(3)
	w := s_set_3(s_new_wide(), v)
	w = s_set_4(w, v)
	w = s_set_5(w, v)
	w = s_rebuild0(w)
	w = s_hop0(w)
	sinkString(6, s_get_3(w))
	sinkString(7, s_get_6(w))
}

func u4() {
	v := source(4)
	w := set_4(new_wide(), v)
	w = set_5(w, v)
	w = set_6(w, v)
	w = rebuild0(w)
	w = hop0(w)
	sink(8, get_4(w))
	sink(9, get_7(w))
}

func s_u4() {
	v := sourceString(4)
	w := s_set_4(s_new_wide(), v)
	w = s_set_5(w, v)
	w = s_set_6(w, v)
	w = s_rebuild0(w)
	w = s_hop0(w)
	sinkString(8, s_get_4(w))
	sinkString(9, s_get_7(w))
}
