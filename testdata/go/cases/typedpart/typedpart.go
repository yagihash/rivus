// Package typedpart: values that hold themselves (a tree, a list with links both ways, a parent, two types that hold each
// other) and containers under a name. The paths that the walks write below them and that their declared types do not have
// are kept as one part of the value above; none of these flows is lost to that, and a field that the type has stays clean
// where it was clean before.
package typedpart

import "example.com/cases/lib"

type tree struct {
	v    string
	kids []*tree
	par  *tree
}

func (t *tree) add(c *tree) *tree {
	c.par = t
	t.kids = append(t.kids, c)
	return t
}

func (t *tree) mark(s string) {
	t.v = s
	for _, k := range t.kids {
		k.mark(s)
	}
}

func (t *tree) root() *tree {
	if t.par == nil {
		return t
	}
	return t.par.root()
}

func down() {
	r, a, b := &tree{}, &tree{}, &tree{}
	r.add(a)
	a.add(b)
	r.mark(lib.Source()) // @source(down)
	lib.Sink(b.v)        // @sink(down)
}

func up() {
	r, a := &tree{}, &tree{}
	r.add(a)
	a.root().v = lib.Source() // @source(up)
	lib.Sink(r.v)             // @sink(up)
}

type link struct {
	v          string
	next, prev *link
}

func (l *link) ins(n *link) {
	n.next = l.next
	n.prev = l
	l.next = n
}

func ring() {
	a, b, c := &link{}, &link{}, &link{}
	a.ins(b)
	b.ins(c)
	a.next.next.v = lib.Source() // @source(ring)
	lib.Sink(c.v)                // @sink(ring)
	lib.Sink(c.prev.next.v)      // @sink(ring)
}

type file struct {
	name, path string
	decls      []*decl
}

type decl struct {
	v     string
	owner *file
}

func (f *file) add(d *decl) {
	d.owner = f
	f.decls = append(f.decls, d)
}

func (d *decl) rename(s string) { d.owner.name = s }

func (f *file) fill(s string) {
	for _, d := range f.decls {
		d.v = s
	}
}

func owner() {
	f, d := &file{}, &decl{}
	f.add(d)
	d.rename(lib.Source()) // @source(owner)
	lib.Sink(f.name)       // @sink(owner)
}

func decls() {
	f, d := &file{}, &decl{}
	f.add(d)
	f.fill(lib.Source()) // @source(decls)
	lib.Sink(d.v)        // @sink(decls)
}

type user struct{ name, mail string }

type users []user

type byName map[string]*user

type team struct {
	all users
	by  byName
}

func (u users) put(s string) { u[0].name = s }

func (t *team) put(s string) { t.all.put(s) }

func (t *team) set(k, s string) { t.by[k].name = s }

func named() {
	t := &team{all: users{{}}, by: byName{"a": {}}}
	t.put(lib.Source())      // @source(slice)
	lib.Sink(t.all[0].name)  // @sink(slice)
	lib.Sink(t.all[0].mail)  // @sink(none)
	t.set("a", lib.Source()) // @source(map)
	lib.Sink(t.by["a"].name) // @sink(map)
	lib.Sink(t.by["a"].mail) // @sink(none)
}

// The value of a type parameter is converted to the pointer type of its constraint.
func putAny[T interface{ *user }](t T, s string) { (*user)(t).name = s }

func constrained() {
	u := &user{}
	putAny(u, lib.Source()) // @source(cons)
	lib.Sink(u.name)        // @sink(cons)
	lib.Sink(u.mail)        // @sink(none)
}

type text string

type doc struct {
	title text
	body  []byte
	n     int
}

func bytesOf(d *doc) {
	d.body = []byte(lib.Source()) // @source(bytes)
	lib.Sink(string(d.body[1:]))  // @sink(bytes)
	lib.Sink(string(d.title))     // @sink(none)
}

func textOf(d *doc) {
	d.title = text(lib.Source())  // @source(text)
	lib.Sink(string(d.title[2:])) // @sink(text)
	lib.Sink(string(d.body))      // @sink(none)
}
