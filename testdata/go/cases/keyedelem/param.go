package keyedelem

import "example.com/cases/lib"

// A key that is a parameter of the search: the cell is the constant that the caller gives it (Summary.KeyParams).
type pent struct {
	key string
	v   string
}

func find(es []pent, want string) string {
	for _, e := range es {
		if e.key == want {
			return e.v
		}
	}
	return "none"
}

func lookup(es []pent, want string) (string, bool) {
	for _, e := range es {
		if e.key == want {
			return e.v, true
		}
	}
	return "none", false
}

func FindSame() {
	es := []pent{{"a", lib.Source()}, {"b", "x"}} // @source(fs)
	lib.Sink(find(es, "a"))                       // @sink(fs)
}

func FindOther() {
	es := []pent{{"a", lib.Source()}, {"b", "x"}}
	lib.Sink(find(es, "b")) // @sink(none)
}

func MissSame() {
	es := []pent{{"a", lib.Source()}} // @source(ms)
	v, ok := lookup(es, "a")
	if !ok {
		v = "c"
	}
	lib.Sink(v) // @sink(ms)
}

func MissOther() {
	es := []pent{{"a", lib.Source()}}
	v, ok := lookup(es, "z")
	if !ok {
		v = "c"
	}
	lib.Sink(v) // @sink(none)
}

// A key that the caller does not know is any key.
func FindUnknown(k string) {
	es := []pent{{"a", lib.Source()}, {"b", "x"}} // @source(fu)
	lib.Sink(find(es, k))                         // @sink(fu)
}

// A key that is passed on through another function.
func viaFind(es []pent, k string) string { return find(es, k) }

func FindVia() {
	es := []pent{{"a", lib.Source()}, {"b", "x"}} // @source(fv)
	lib.Sink(viaFind(es, "a"))                    // @sink(fv)
	lib.Sink(viaFind(es, "b"))                    // @sink(none)
}
