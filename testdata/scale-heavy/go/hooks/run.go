package main

func run_int() {
	drive()
}

func run_string() {
	s_drive()
}

var lanes = []lane{
	{"int", 14, run_int},
	{"string", 14, run_string},
}
