package main

func f5(s int) int {
	return f4(f4(s))
}

func s_f5(s string) string {
	return s_f4(s_f4(s))
}

func f6(s int) int {
	return f5(f5(s))
}

func s_f6(s string) string {
	return s_f5(s_f5(s))
}

func f7(s int) int {
	return f6(f6(s))
}

func s_f7(s string) string {
	return s_f6(s_f6(s))
}

func f8(s int) int {
	return f7(f7(s))
}

func s_f8(s string) string {
	return s_f7(s_f7(s))
}

func f9(s int) int {
	return f8(f8(s))
}

func s_f9(s string) string {
	return s_f8(s_f8(s))
}
