package methodalias

import "example.com/cases/lib"

// A method that holds more than a summary's aliases are bounded to: the note is due for the last of them too.

type Many struct {
	f00 *O
	f01 *O
	f02 *O
	f03 *O
	f04 *O
	f05 *O
	f06 *O
	f07 *O
	f08 *O
	f09 *O
	f10 *O
	f11 *O
	f12 *O
	f13 *O
	f14 *O
	f15 *O
	f16 *O
	f17 *O
	f18 *O
	f19 *O
	f20 *O
	f21 *O
	f22 *O
	f23 *O
	f24 *O
	f25 *O
	f26 *O
	f27 *O
	f28 *O
	f29 *O
	f30 *O
	f31 *O
	f32 *O
}

func (*F) Many(o *O) *Many {
	return &Many{
		f00: o,
		f01: o,
		f02: o,
		f03: o,
		f04: o,
		f05: o,
		f06: o,
		f07: o,
		f08: o,
		f09: o,
		f10: o,
		f11: o,
		f12: o,
		f13: o,
		f14: o,
		f15: o,
		f16: o,
		f17: o,
		f18: o,
		f19: o,
		f20: o,
		f21: o,
		f22: o,
		f23: o,
		f24: o,
		f25: o,
		f26: o,
		f27: o,
		f28: o,
		f29: o,
		f30: o,
		f31: o,
		f32: o,
	}
}

func NoteMany(f *F) {
	o := &O{}
	f.Many(o).f32.name = lib.Source()
	lib.Sink(o.name)
}
