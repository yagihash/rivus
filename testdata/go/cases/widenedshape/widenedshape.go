// Package widenedshape: a function that puts more parts of one parameter into one output than a summary keeps apart
// (maxOutElems). The parts are merged into the whole parameter, which says "some part of it" and not which one, so a
// caller cannot keep the shape: what is below one part is below whatever the output holds, not at the place that the part
// had in the argument.
package widenedshape

import "example.com/cases/lib"

type pair struct{ A, B string }

type table struct {
	P0  pair
	P1  pair
	P2  pair
	P3  pair
	P4  pair
	P5  pair
	P6  pair
	P7  pair
	P8  pair
	P9  pair
	P10 pair
	P11 pair
	P12 pair
	P13 pair
	P14 pair
	P15 pair
	P16 pair
	P17 pair
	P18 pair
	P19 pair
	P20 pair
	P21 pair
	P22 pair
	P23 pair
	P24 pair
}

func rows(b *table) []pair {
	return []pair{
		b.P0,
		b.P1,
		b.P2,
		b.P3,
		b.P4,
		b.P5,
		b.P6,
		b.P7,
		b.P8,
		b.P9,
		b.P10,
		b.P11,
		b.P12,
		b.P13,
		b.P14,
		b.P15,
		b.P16,
		b.P17,
		b.P18,
		b.P19,
		b.P20,
		b.P21,
		b.P22,
		b.P23,
		b.P24,
	}
}

// Read reads the field of a row that the source is in: the output of rows says only that a row is some part of b.
func Read() {
	b := &table{}
	b.P3.A = lib.Source() // @source(widened)
	r := rows(b)
	lib.Sink(r[3].A) // @sink(widened)
}
