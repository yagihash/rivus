package main

func run_int() {
	u0()
	u1()
	u2()
	u3()
	u4()
	u5()
	u6()
	u7()
	u8()
	u9()
	u10()
	u11()
}

func run_string() {
	s_u0()
	s_u1()
	s_u2()
	s_u3()
	s_u4()
	s_u5()
	s_u6()
	s_u7()
	s_u8()
	s_u9()
	s_u10()
	s_u11()
}

var lanes = []lane{
	{"int", 12, run_int},
	{"string", 12, run_string},
}
