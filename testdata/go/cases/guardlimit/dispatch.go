package guardlimit

import "example.com/cases/lib"

// More guards than are kept, around a call through an interface: which implementation the caller gives still decides which
// sink the flow reaches. A "from" reaches the "to" of the same name only.
type out interface{ send(string) }

type o1 struct{}
type o2 struct{}

func (o1) send(s string) { lib.Sink(s) } // to:k1
func (o2) send(s string) { lib.Sink(s) } // to:k2

// The five branches and the call are in one function.
func send(o out, s string, a, b, c, d, e bool) {
	if a {
		if b {
			if c {
				if d {
					if e {
						o.send(s)
					}
				}
			}
		}
	}
}

// Two calls of one function with other implementations: the guard kept for one call says nothing of the other.
func Here(a, b, c, d, e bool) {
	send(o1{}, lib.Source(), a, b, c, d, e) // from:here1
	send(o2{}, lib.Source(), a, b, c, d, e) // from:here2
}

// The branches are over two functions, and the implementation is given above both.
func inner(o out, s string, d, e bool) {
	if d {
		if e {
			o.send(s)
		}
	}
}

func outer(o out, s string, a, b, c, d, e bool) {
	if a {
		if b {
			if c {
				inner(o, s, d, e)
			}
		}
	}
}

func Across(a, b, c, d, e bool) {
	outer(o1{}, lib.Source(), a, b, c, d, e) // from:across1
	outer(o2{}, lib.Source(), a, b, c, d, e) // from:across2
}

// Which one it is is not told: both.
func Either(first, a, b, c, d, e bool) {
	var o out = o1{}
	if first {
		o = o2{}
	}
	send(o, lib.Source(), a, b, c, d, e) // from:either
}
