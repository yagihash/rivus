package main

import (
	"database/sql"
	"net"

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

// kind is not a constant: a condition on it is not read.
var kind string

// safe calls: a condition of the row says that they are no command sink, so the command inside is not told either; the
// query inside is of another category.
func notWhenSafe() { depsinks.Typed(db, "data", source()) }

func onlyWhenSafe() { depsinks.Allowed(db, "data", source()) }

// hit calls: the sink of the row alone tells the command.
func notWhenHit() { depsinks.Typed(db, "run", source()) }

func onlyWhenHit() { depsinks.Allowed(db, "run", source()) }

// unread calls: not_when keeps the sink of the row; only_when takes it away without having read the argument, so the
// sink inside is told.
func notWhenUnread() { depsinks.Typed(db, kind, source()) }

func onlyWhenUnread() { depsinks.Allowed(db, kind, source()) }

// a condition of one implementation says nothing of a call that may reach the other
func otherImpl() { depsinks.NewKinded(kind == "").Exec("data", source()) }

// box holds a Quiet or not: whether the row of Boxed speaks of a call on it is not decided.
var box any = 3

func init() {
	if kind == "" {
		box = depsinks.Quiet{}
	}
}

// the condition that says safe is that of a row that may not speak of the call, so the sink inside is told
func typeUnread() { depsinks.Boxed(box, "data", source()) }

func typeSafe() { depsinks.Boxed(depsinks.Quiet{}, "data", source()) }

// only the field beside the one that is run is from the source: the sink is told all the same, with the mark of the cut
func sibling() {
	var n depsinks.Sibling
	n.A.B.C = source()
	depsinks.Other(&n)
}

// inside the dependency the value only looks like it may reach the address that is dialed
func guessed() { depsinks.NewDB().Exec(source()) }

// the same value at a sink of this program is a finding
func guessedOwn() { _, _ = net.Dial("tcp", depsinks.NewDB().Exec(source())) }

// the two ways to one sink: the source takes both, or only the marked one
func either() {
	s := source()
	depsinks.Either(nil, s, s)
}

func neither() { depsinks.Either(nil, source(), "ls") }

// one source and one call into the dependency, from two functions: the one that is looked at first only has the marked way
func shared() string { return source() }

func relayed(s string) { depsinks.Either(nil, "", s) }

func sharedGuessed() { relayed(depsinks.Blur(nil, shared())) }

func sharedPlain() { relayed(shared()) }

// the clear way is told, though the widened one is shorter
func far() {
	var n depsinks.Nested
	n.A.B.C = source()
	depsinks.Far(&n, n.A.B.C)
}

// two sinks behind one call, one of which is reached by the marked way only
func split() {
	s := source()
	depsinks.Split(nil, s, s)
}

// the sources of a dependency are not the program's inputs
func ownInput() {
	depsinks.OwnInput()
	depsinks.One(depsinks.Input())
}

func main() {
	configured()
	ownInput()
	notWhenSafe()
	onlyWhenSafe()
	notWhenHit()
	onlyWhenHit()
	notWhenUnread()
	onlyWhenUnread()
	otherImpl()
	typeUnread()
	typeSafe()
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
	sibling()
	guessed()
	guessedOwn()
	either()
	neither()
	sharedGuessed()
	sharedPlain()
	far()
	split()
}
