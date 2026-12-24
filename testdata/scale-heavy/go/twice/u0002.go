package main

func f10(s int) int {
	return f9(f9(s))
}

func s_f10(s string) string {
	return s_f9(s_f9(s))
}

func f11(s int) int {
	return f10(f10(s))
}

func s_f11(s string) string {
	return s_f10(s_f10(s))
}

func f12(s int) int {
	return f11(f11(s))
}

func u0() {
	sink(0, f12(source(0)))
	f12(source(1))
}

func s_f12(s string) string {
	return s_f11(s_f11(s))
}

func s_u0() {
	sinkString(0, s_f12(sourceString(0)))
	s_f12(sourceString(1))
}
