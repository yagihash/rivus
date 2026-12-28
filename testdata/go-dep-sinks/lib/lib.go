// Package depsinks is a dependency whose functions run commands and queries that no model row names.
package depsinks

import (
	"database/sql"
	"os/exec"
)

// One runs s one function deep.
func One(s string) { _ = exec.Command(s).Run() }

// Two is One two functions deep.
func Two(s string) { One(s) }

// Four is One four functions deep.
func Four(s string) { three(s) }

func three(s string) { Two(s) }

// Both runs s as a command and as a query.
func Both(db *sql.DB, s string) {
	_ = exec.Command(s).Run()
	_, _ = db.Query(s)
}

// Modeled runs s, and the rules of the app name it as a sink of the same category.
func Modeled(s string) { One(s) }

// Constant runs a command that does not come from its argument, and passes s on to nothing.
func Constant(s string) {
	_ = s
	_ = exec.Command("ls").Run()
}

// Neighbor runs cmd; other is only measured.
func Neighbor(cmd, other string) int {
	_ = exec.Command(cmd).Run()
	return len(other)
}

// Nested is deeper than the paths of a dependency are told apart.
type Nested struct {
	A struct{ B struct{ C string } }
}

// Deep runs a field three fields down.
func Deep(n *Nested) { _ = exec.Command(n.A.B.C).Run() }

// Fixed runs a command that the source cannot choose.
func Fixed() { One("ls") }

// Again runs s twice: two sinks of one category behind one call.
func Again(s string) {
	One(s)
	_ = exec.Command(s).Run()
}

// Mixed runs s as it is, and a field of n that is deeper than the paths are told apart.
func Mixed(n *Nested, s string) {
	Deep(n)
	_ = exec.Command(s).Run()
}

// Runner is a sink behind a call through an interface.
type Runner interface{ Run(string) }

type shell struct{}

func (shell) Run(s string) { One(s) }

// NewRunner is the one Runner there is.
func NewRunner() Runner { return shell{} }

// Command is run by RunConfigured, with no argument of the call.
var Command string

// RunConfigured runs what was put in Command.
func RunConfigured() { _ = exec.Command(Command).Run() }

// input is a source of the rules of the app, read inside the dependency only.
func input() string { return "x" }

// Input returns what the dependency reads itself.
func Input() string { return input() }

// OwnInput runs what it reads itself.
func OwnInput() { One(input()) }

// Typed runs s as a command and as a query; the rules of the app say that kind "data" runs no command.
func Typed(db *sql.DB, kind, s string) { Both(db, s) }

// Allowed is Typed, and the rules of the app say that it runs a command only for kind "run".
func Allowed(db *sql.DB, kind, s string) { Both(db, s) }

// Kinded is a sink behind a call through an interface, where the rules say something of one implementation only.
type Kinded interface{ Exec(kind, s string) }

// Quiet is the implementation that the rules name.
type Quiet struct{}

// Exec runs nothing: the rules of the app say that it is a sink but for kind "data".
func (Quiet) Exec(kind, s string) {}

type loud struct{}

func (loud) Exec(kind, s string) { One(s) }

// NewKinded is one of the two.
func NewKinded(quiet bool) Kinded {
	if quiet {
		return Quiet{}
	}
	return loud{}
}

// Boxed runs s; the row of the app speaks of it only where w is a Quiet, and says that kind "data" runs no command.
func Boxed(w any, kind, s string) { One(s) }

// Duo runs a and b; the row of the app names a only.
func Duo(a, b string) {
	One(a)
	One(b)
}

// Pair runs s; the row of the app speaks of cmd, and says that kind "data" makes it none.
func Pair(kind, cmd, s string) { One(s) }

// Label runs its receiver; the row of the app names the argument of Run.
type Label string

// Run runs l.
func (l Label) Run(s string) { One(string(l)) }

// Raw does nothing: the rules of the app say that it runs s as a command and as a query, at one place.
func Raw(s string) {}

// Wrap is Raw one function deep; the row of the app says of it that it runs s as a command.
func Wrap(s string) { Raw(s) }

// Guarded is Wrap, and the row of the app says that kind "data" runs no command.
func Guarded(kind, s string) { Raw(s) }
