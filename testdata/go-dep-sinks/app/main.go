package main

import (
	"database/sql"

	"example.invalid/depsinks"
)

var db *sql.DB

// source is the input of the program (model.yaml).
func source() string { return "x" }

func direct() { depsinks.One(source()) }

func two() { depsinks.Two(source()) }

func four() { depsinks.Four(source()) }

func relay(s string) { depsinks.Two(s) }

func through() { relay(source()) }

func twice() {
	s := source()
	depsinks.Two(s)
	depsinks.Two(s)
}

func both() { depsinks.Both(db, source()) }

func modeled() { depsinks.Modeled(source()) }

func constant() {
	depsinks.One("ls")
	depsinks.Constant(source())
	depsinks.Fixed()
}

func neighbor() { depsinks.Neighbor("ls", source()) }

func deep() {
	var n depsinks.Nested
	n.A.B.C = source()
	depsinks.Deep(&n)
}

func again() { depsinks.Again(source()) }

func mixed() {
	var n depsinks.Nested
	n.A.B.C = source()
	depsinks.Mixed(&n, n.A.B.C)
}

func dynamic() { depsinks.NewRunner().Run(source()) }

// configured reaches its sink through a package variable: there is no call of the project that the data goes into.
func configured() {
	depsinks.Command = source()
	depsinks.RunConfigured()
}

// the sources of a dependency are not the program's inputs
func ownInput() {
	depsinks.OwnInput()
	depsinks.One(depsinks.Input())
}

func main() {
	configured()
	ownInput()
	again()
	mixed()
	dynamic()
	direct()
	two()
	four()
	through()
	twice()
	both()
	modeled()
	constant()
	neighbor()
	deep()
}
