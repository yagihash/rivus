package main

func run_int() {
	drive()
}

func run_string() {
	s_drive()
}

var lanes = []lane{
	{"int", 9, run_int},
	{"string", 9, run_string},
}
