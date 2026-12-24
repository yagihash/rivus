package main

func run_int() {
	u0()
	u1()
	u2()
}

func run_string() {
	s_u0()
	s_u1()
	s_u2()
}

var lanes = []lane{
	{"int", 6, run_int},
	{"string", 6, run_string},
}
