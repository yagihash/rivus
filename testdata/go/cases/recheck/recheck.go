// Package recheck: flows through deep and wide structs, which the analysis reports with a note that the value was
// spread over a whole struct (a path cut at the depth limit, or a widened output). The walk of recheck follows each of
// the Real functions without a cut and says that the value reaches the sink; each of the Unsure ones puts the value
// beside what the sink reads, or in another object, and the walk says unknown.
package recheck

import "example.com/cases/lib"

// Fields at depth 3, 4 and 5, written by one function and read by another.
type d3 struct{ a *d3a }
type d3a struct{ b *d3b }
type d3b struct{ v, w string }

type d4 struct{ x *d3 }
type d5 struct{ y *d4 }

func set3(s *d3, v string) { s.a.b.v = v }
func use3(s *d3)           { lib.Sink(s.a.b.v) }

func new3() *d3 { return &d3{a: &d3a{b: &d3b{}}} }

func set4(s *d4, v string) { set3(s.x, v) }
func use4(s *d4)           { use3(s.x) }

func set5(s *d5, v string) { set4(s.y, v) }
func use5(s *d5)           { use4(s.y) }

func RealDepth3() {
	s := &d3{a: &d3a{b: &d3b{}}}
	set3(s, lib.Source()) // @source(depth3)
	use3(s)
}

func RealDepth4() {
	s := &d4{x: &d3{a: &d3a{b: &d3b{}}}}
	set4(s, lib.Source()) // @source(depth4)
	use4(s)
}

func RealDepth5() {
	s := &d5{y: &d4{x: &d3{a: &d3a{b: &d3b{}}}}}
	set5(s, lib.Source()) // @source(depth5)
	use5(s)
}

// The same through constructors.
func new4() *d4 { return &d4{x: new3()} }
func new5() *d5 { return &d5{y: new4()} }

func RealNew3() {
	s := new3()
	set3(s, lib.Source()) // @source(new3)
	use3(s)
}

func RealNew4() {
	s := new4()
	set4(s, lib.Source()) // @source(new4)
	use4(s)
}

func RealNew5() {
	s := new5()
	set5(s, lib.Source()) // @source(new5)
	use5(s)
}

// A list of deep structs.
func RealList() {
	l := []*d4{new4()}
	set4(l[0], lib.Source()) // @source(list)
	for _, s := range l {
		use4(s)
	}
}

// c.cfg.net.addr
type client struct{ cfg *config }
type config struct{ net *netConfig }
type netConfig struct{ addr, name string }

func newClient(addr string) *client { return &client{cfg: &config{net: &netConfig{addr: addr}}} }

func (c *client) dial() { lib.Sink(c.cfg.net.addr) }

func (c *client) run() { c.dial() }

func RealClient() {
	c := newClient(lib.Source()) // @source(client)
	c.run()
}

// Thirty fields, concatenated and listed.
type wide struct {
	F0  string
	F1  string
	F2  string
	F3  string
	F4  string
	F5  string
	F6  string
	F7  string
	F8  string
	F9  string
	F10 string
	F11 string
	F12 string
	F13 string
	F14 string
	F15 string
	F16 string
	F17 string
	F18 string
	F19 string
	F20 string
	F21 string
	F22 string
	F23 string
	F24 string
	F25 string
	F26 string
	F27 string
	F28 string
	F29 string
}

type wideBox struct{ in *wideIn }
type wideIn struct{ w *wide }

func fill(b *wideBox, v string) {
	b.in.w.F0 = v
	b.in.w.F1 = v
	b.in.w.F2 = v
	b.in.w.F3 = v
	b.in.w.F4 = v
	b.in.w.F5 = v
	b.in.w.F6 = v
	b.in.w.F7 = v
	b.in.w.F8 = v
	b.in.w.F9 = v
	b.in.w.F10 = v
	b.in.w.F11 = v
	b.in.w.F12 = v
	b.in.w.F13 = v
	b.in.w.F14 = v
	b.in.w.F15 = v
	b.in.w.F16 = v
	b.in.w.F17 = v
	b.in.w.F18 = v
	b.in.w.F19 = v
	b.in.w.F20 = v
	b.in.w.F21 = v
	b.in.w.F22 = v
	b.in.w.F23 = v
	b.in.w.F24 = v
	b.in.w.F25 = v
	b.in.w.F26 = v
	b.in.w.F27 = v
	b.in.w.F28 = v
	b.in.w.F29 = v
}

func concat(b *wideBox) {
	w := b.in.w
	lib.Sink(w.F0 + w.F1 + w.F2 + w.F3 + w.F4 + w.F5 + w.F6 + w.F7 + w.F8 + w.F9 + w.F10 + w.F11 + w.F12 + w.F13 + w.F14 + w.F15 + w.F16 + w.F17 + w.F18 + w.F19 + w.F20 + w.F21 + w.F22 + w.F23 + w.F24 + w.F25 + w.F26 + w.F27 + w.F28 + w.F29)
}

func listed(b *wideBox) {
	w := b.in.w
	for _, s := range []string{w.F0, w.F1, w.F2, w.F3, w.F4, w.F5, w.F6, w.F7, w.F8, w.F9, w.F10, w.F11, w.F12, w.F13, w.F14, w.F15, w.F16, w.F17, w.F18, w.F19, w.F20, w.F21, w.F22, w.F23, w.F24, w.F25, w.F26, w.F27, w.F28, w.F29} {
		lib.Sink(s)
	}
}

func RealConcat() {
	b := &wideBox{in: &wideIn{w: &wide{}}}
	fill(b, lib.Source()) // @source(concat)
	concat(b)
}

func RealWideList() {
	b := &wideBox{in: &wideIn{w: &wide{}}}
	fill(b, lib.Source()) // @source(widelist)
	listed(b)
}

// Two paths to one sink, of which the one shown has the note.
func use4too(s *d4) { lib.Sink(s.x.a.b.v) }

func RealTwoPaths(deep bool) {
	v := lib.Source() // @source(twopaths)
	s := new4()
	if deep {
		set4(s, v)
	} else {
		s.x.a.b.v = v
	}
	use4too(s)
}

// What follows puts the value beside what is read.
type peer struct{ addr string }
type errInfo struct{ msg string }
type reader struct {
	peer *peer
	err  *errInfo
	note string
}
type pgConn struct{ rr reader }
type conn struct{ pg, other *pgConn }
type app struct{ db *conn }

func newApp() *app {
	return &app{db: &conn{pg: &pgConn{rr: reader{peer: &peer{addr: "db"}}}, other: &pgConn{}}}
}

func setMsg(a *app, q string)    { a.db.pg.rr.err = &errInfo{msg: q} }
func setReader(a *app, r reader) { a.db.pg.rr = r }
func useAddr(r *reader)          { lib.Sink(r.peer.addr) }
func useAll(a *app)              { lib.Sink(a.db.pg.rr.peer.addr) }

func UnsureErrAddr() {
	a := newApp()
	setMsg(a, lib.Source()) // @source(erraddr)
	useAddr(&a.db.pg.rr)
}

func UnsureErrAll() {
	a := newApp()
	setMsg(a, lib.Source()) // @source(errall)
	useAll(a)
}

func UnsureReader() {
	a := newApp()
	setReader(a, reader{peer: &peer{addr: "x"}, note: lib.Source()}) // @source(readernote)
	useAll(a)
}

func UnsureLiteral() {
	a := &app{db: &conn{pg: &pgConn{rr: reader{peer: &peer{addr: "x"}, err: &errInfo{msg: lib.Source()}}}}} // @source(literal)
	useAll(a)
}

func UnsureCopy() {
	a := newApp()
	setMsg(a, lib.Source()) // @source(copyrr)
	r := a.db.pg.rr
	useAddr(&r)
}

func UnsureListOfApps() {
	l := []*app{newApp()}
	setMsg(l[0], lib.Source()) // @source(applist)
	useAll(l[0])
}

// Two objects of one type, of which one gets the value.
type outer struct{ in *app }

func setOuter(o *outer, q string) { o.in.db.pg.rr.peer.addr = q }
func useOuter(o *outer)           { lib.Sink(o.in.db.other.rr.peer.addr) }

func UnsureTwoObjects() {
	o := &outer{in: newApp()}
	setOuter(o, lib.Source()) // @source(twoobjects)
	useOuter(o)
}

// The value is overwritten before the sink reads it.
func UnsureOverwritten() {
	s := new4()
	set4(s, lib.Source()) // @source(overwritten)
	set4(s, "x")
	use4(s)
}

// Three structs of one type are on the path.
type node struct {
	next *node
	v    string
}

func UnsureRepeated() {
	n := &node{next: &node{next: &node{next: &node{}}}}
	n.next.next.next.v = lib.Source() // @source(repeated)
	lib.Sink(n.next.next.next.v)
}
