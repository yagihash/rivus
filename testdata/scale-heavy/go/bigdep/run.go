package main

func run_int() {
	u0()
	u1()
	u2()
	u3()
	u4()
	u5()
}

func run_string() {
	s_u0()
	s_u1()
	s_u2()
	s_u3()
	s_u4()
	s_u5()
}

var lanes = []lane{
	{"int", 6, run_int},
	{"string", 6, run_string},
}
