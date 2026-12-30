// Package boxedmany: a holder of a struct in an interface that is made in more places than a write is followed to. The
// write may be missed, and then the result says that the limit cut it.
package boxedmany

import "example.com/cases/lib"

type obj struct{ a string }

type putter interface{ Put(s string) }

type val struct{ o *obj }

func (v val) Put(s string) { v.o.a = s }

type holder struct{ p putter }

func Many(k int) {
	o := &obj{}
	h := holder{val{o: o}}
	switch k {
	case 0:
		h = holder{val{o: o}}
	case 1:
		h = holder{val{o: o}}
	case 2:
		h = holder{val{o: o}}
	case 3:
		h = holder{val{o: o}}
	case 4:
		h = holder{val{o: o}}
	case 5:
		h = holder{val{o: o}}
	case 6:
		h = holder{val{o: o}}
	case 7:
		h = holder{val{o: o}}
	case 8:
		h = holder{val{o: o}}
	case 9:
		h = holder{val{o: o}}
	case 10:
		h = holder{val{o: o}}
	case 11:
		h = holder{val{o: o}}
	case 12:
		h = holder{val{o: o}}
	case 13:
		h = holder{val{o: o}}
	case 14:
		h = holder{val{o: o}}
	case 15:
		h = holder{val{o: o}}
	case 16:
		h = holder{val{o: o}}
	case 17:
		h = holder{val{o: o}}
	case 18:
		h = holder{val{o: o}}
	case 19:
		h = holder{val{o: o}}
	case 20:
		h = holder{val{o: o}}
	case 21:
		h = holder{val{o: o}}
	case 22:
		h = holder{val{o: o}}
	case 23:
		h = holder{val{o: o}}
	case 24:
		h = holder{val{o: o}}
	case 25:
		h = holder{val{o: o}}
	case 26:
		h = holder{val{o: o}}
	case 27:
		h = holder{val{o: o}}
	case 28:
		h = holder{val{o: o}}
	case 29:
		h = holder{val{o: o}}
	case 30:
		h = holder{val{o: o}}
	case 31:
		h = holder{val{o: o}}
	case 32:
		h = holder{val{o: o}}
	case 33:
		h = holder{val{o: o}}
	case 34:
		h = holder{val{o: o}}
	case 35:
		h = holder{val{o: o}}
	case 36:
		h = holder{val{o: o}}
	case 37:
		h = holder{val{o: o}}
	case 38:
		h = holder{val{o: o}}
	case 39:
		h = holder{val{o: o}}
	case 40:
		h = holder{val{o: o}}
	case 41:
		h = holder{val{o: o}}
	case 42:
		h = holder{val{o: o}}
	case 43:
		h = holder{val{o: o}}
	case 44:
		h = holder{val{o: o}}
	case 45:
		h = holder{val{o: o}}
	case 46:
		h = holder{val{o: o}}
	case 47:
		h = holder{val{o: o}}
	case 48:
		h = holder{val{o: o}}
	case 49:
		h = holder{val{o: o}}
	case 50:
		h = holder{val{o: o}}
	case 51:
		h = holder{val{o: o}}
	case 52:
		h = holder{val{o: o}}
	case 53:
		h = holder{val{o: o}}
	case 54:
		h = holder{val{o: o}}
	case 55:
		h = holder{val{o: o}}
	case 56:
		h = holder{val{o: o}}
	case 57:
		h = holder{val{o: o}}
	case 58:
		h = holder{val{o: o}}
	case 59:
		h = holder{val{o: o}}
	case 60:
		h = holder{val{o: o}}
	case 61:
		h = holder{val{o: o}}
	case 62:
		h = holder{val{o: o}}
	case 63:
		h = holder{val{o: o}}
	case 64:
		h = holder{val{o: o}}
	case 65:
		h = holder{val{o: o}}
	case 66:
		h = holder{val{o: o}}
	case 67:
		h = holder{val{o: o}}
	case 68:
		h = holder{val{o: o}}
	case 69:
		h = holder{val{o: o}}
	}
	h.p.Put(lib.Source())
	lib.Sink(o.a)
}
