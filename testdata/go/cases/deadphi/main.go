// Package deadphi: a caller gives the constant that decides a branch, and the object or value picked by the branch is read after
// the arms have joined: the arm that the constant rules out is not read there.
package deadphi

import "example.com/cases/lib"

type cell struct{ v string }

type holder struct{ x, y *cell }

// pick chooses an object in an arm and reads it after the join.
func pick(h *holder, f string) {
	a := h.y
	switch f {
	case "x":
		a = h.x
	}
	lib.SinkAny(a.v) // @sink(local)
}

// two chooses in two arms, so that neither choice is what came before the branch.
func two(h *holder, f string) {
	var a *cell
	if f == "x" {
		a = h.x
	} else {
		a = h.y
	}
	lib.SinkAny(a.v) // @sink(arms)
}

// get chooses in one function and another reads what it gives back.
func get(h *holder, f string) string {
	var a *cell
	if f == "x" {
		a = h.x
	} else {
		a = h.y
	}
	return a.v
}

// hand chooses and a function that it calls reads.
func hand(h *holder, f string) {
	a := h.y
	if f == "x" {
		a = h.x
	}
	show(a)
}

func show(c *cell) { lib.SinkAny(c.v) } // @sink(show)

// str chooses a value that is not a pointer, and writes it: the one read before the branch comes through the arm that
// keeps it.
func str(h *holder, out *cell, f string) {
	s := h.x.v
	if f == "x" {
		lib.SinkAny("k") // an arm of its own: an empty one is no block
	} else {
		s = h.y.v
	}
	out.v = s
}

// deep is str under more conditions than a flow keeps as its guards: the guards no longer drop what the join takes.
func deep(h *holder, f string, n int) {
	if n > 0 {
		if n > 1 {
			if n > 2 {
				if n > 3 {
					if n > 4 {
						s := h.x.v
						if f == "x" {
							lib.SinkAny("k")
						} else {
							s = h.y.v
						}
						lib.SinkAny(s) // @sink(deep)
					}
				}
			}
		}
	}
}

// OtherSide: x is given the source, and the constant takes the side of y.
func OtherSide() {
	h := &holder{x: &cell{}, y: &cell{}}
	h.x.v = lib.Source()
	pick(h, "y")
	two(h, "y")
	out := &cell{}
	str(h, out, "y")
	lib.SinkAny(out.v) // @sink(none)
	hand(h, "y")
	deep(h, "y", len(h.x.v))
	lib.SinkAny(get(h, "y")) // @sink(none)
}

// The same shapes, where the constant takes the side of the source.
func SideLocal() {
	h := &holder{x: &cell{}, y: &cell{}}
	h.x.v = lib.Source() // @source(local)
	pick(h, "x")
}

func SideArms() {
	h := &holder{x: &cell{}, y: &cell{}}
	h.y.v = lib.Source() // @source(arms)
	two(h, "y")
}

func SideCross() {
	h := &holder{x: &cell{}, y: &cell{}}
	h.x.v = lib.Source()     // @source(cross)
	lib.SinkAny(get(h, "x")) // @sink(cross)
}

func SideHand() {
	h := &holder{x: &cell{}, y: &cell{}}
	h.x.v = lib.Source() // @source(show)
	hand(h, "x")
}

func SideStr() {
	h := &holder{x: &cell{}, y: &cell{}}
	h.y.v = lib.Source() // @source(str)
	out := &cell{}
	str(h, out, "y")
	lib.SinkAny(out.v) // @sink(str)
}

func SideDeep() {
	h := &holder{x: &cell{}, y: &cell{}}
	h.y.v = lib.Source() // @source(deep)
	deep(h, "y", len(h.x.v))
}

// A value that is only known when the program runs takes both arms.
func Runtime(f string) {
	h := &holder{x: &cell{}, y: &cell{}}
	h.x.v = lib.Source() // @source(runtime)
	runtimeTwo(h, f)
}

func runtimeTwo(h *holder, f string) {
	var a *cell
	if f == "x" {
		a = h.x
	} else {
		a = h.y
	}
	lib.SinkAny(a.v) // @sink(runtime)
}

// The back edge of a loop comes from a block that runs: what an arm picked in one round is read in the next.
func Loop(n int) {
	h := &holder{x: &cell{}, y: &cell{}}
	h.x.v = lib.Source() // @source(loop)
	loop(h, "x", n)
}

func loop(h *holder, f string, n int) {
	a := h.y
	for i := 0; i < n; i++ {
		lib.SinkAny(a.v) // @sink(loop)
		if f == "x" {
			a = h.x
		}
	}
}
