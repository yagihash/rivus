package main

func f0(s int) int {
	return s
}

func s_f0(s string) string {
	return s
}

func f1(s int) int {
	return f0(f0(s))
}

func s_f1(s string) string {
	return s_f0(s_f0(s))
}

func f2(s int) int {
	return f1(f1(s))
}

func s_f2(s string) string {
	return s_f1(s_f1(s))
}

func f3(s int) int {
	return f2(f2(s))
}

func s_f3(s string) string {
	return s_f2(s_f2(s))
}

func f4(s int) int {
	return f3(f3(s))
}

func s_f4(s string) string {
	return s_f3(s_f3(s))
}
