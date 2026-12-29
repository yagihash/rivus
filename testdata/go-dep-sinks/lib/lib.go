// Package depsinks is a dependency whose functions run commands and queries that no model row names.
package depsinks

import (
	"database/sql"
	"net"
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

// Sibling is deeper than the paths of a dependency are told apart, with two fields there.
type Sibling struct {
	A struct{ B struct{ C, D string } }
}

// Other runs the field beside C.
func Other(n *Sibling) { _ = exec.Command(n.A.B.D).Run() }

// DB sends what it is given to its server, and dials it again where reading the answer failed. What is given to Exec is
// spread over the connection, which is deeper than the paths are told apart, and then goes through calls that nothing is
// known of: the address that is dialed only looks like it may come from there.
type DB struct{ c *conn }

type conn struct {
	nc net.Conn
	m  multi
	r  reader
}

type multi struct {
	c   *conn
	rr  *reader
	err error
}

type reader struct {
	c   *conn
	err error
}

type werr struct{ err error }

func (w *werr) Error() string { return w.err.Error() }

// NewDB is a DB that is connected to nothing.
func NewDB() *DB { return &DB{c: &conn{}} }

func (c *conn) exec(sql string) *multi {
	c.m = multi{c: c}
	if _, err := c.nc.Write([]byte(sql)); err != nil {
		c.m.err = &werr{err}
	}
	c.r = reader{c: c}
	c.m.rr = &c.r
	return &c.m
}

func (r *reader) close() string {
	if r.err != nil {
		return r.c.cancel()
	}
	return ""
}

func (c *conn) cancel() string {
	addr := c.nc.RemoteAddr().String()
	_, _ = net.Dial("tcp", addr)
	return addr
}

// Exec sends sql, and gives back the address that was dialed again.
func (d *DB) Exec(sql string) string {
	m := d.c.exec(sql)
	return m.rr.close()
}

// Guesser has no implementation: nothing is known of what it gives back.
type Guesser interface{ Guess(string) string }

// spread gives s back from deeper than the paths are told apart.
func spread(s string) string {
	var n Sibling
	n.A.B.C = s
	return n.A.B.C
}

// Plain makes Either run b.
var Plain bool

// Either runs a, which was spread and then guessed, or b, which gets there as it is by a longer way. The choice is not
// one of the arguments: a condition on those would be kept with the flow.
func Either(g Guesser, a, b string) {
	v := g.Guess(spread(a))
	if Plain {
		v = hop1(b)
	}
	_ = exec.Command(v).Run()
}

func hop1(s string) string { return hop2(s) }
func hop2(s string) string { return hop3(s) }
func hop3(s string) string { return hop4(s) }
func hop4(s string) string { return hop5(s) }
func hop5(s string) string { return hop6(s) }
func hop6(s string) string { return s }

// Blur gives back what Either makes of its a.
func Blur(g Guesser, s string) string { return g.Guess(spread(s)) }

// Far runs a field of n that is deeper than the paths are told apart, and s by a longer way.
func Far(n *Nested, s string) {
	Deep(n)
	One(hop1(s))
}

// Split runs a, which was spread and then guessed, and b by another sink.
func Split(g Guesser, a, b string) {
	_ = exec.Command(g.Guess(spread(a))).Run()
	One(hop1(b))
}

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
