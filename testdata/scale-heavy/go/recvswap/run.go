package main

func run_int() {
	spine := build(9)
	d0(spine)
	d1(spine)
	d2(spine)
	readout(spine[0])
}

func run_string() {
	spine := s_build(9)
	s_d0(spine)
	s_d1(spine)
	s_d2(spine)
	s_readout(spine[0])
}

var lanes = []lane{
	{"int", 10, run_int},
	{"string", 10, run_string},
}
