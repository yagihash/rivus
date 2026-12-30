// Package litgetter: a field of an element of a slice that a literal made, read through a getter that hands the slice
// back. A function whose name ends in F has a flow; one that ends in C has none (the field read is not the one that
// holds the value).
package litgetter

import "example.com/cases/lib"

type row struct{ Key, Name string }

type db struct{ rows []row }

func (d *db) scan() []row { return d.rows }

func OtherC() {
	d := &db{rows: []row{{Key: lib.Source(), Name: "seed"}}} // @source(otherc)
	lib.Sink(d.scan()[0].Name)                               // @sink(otherc_bad)
}

func SameF() {
	d := &db{rows: []row{{Key: "seed", Name: lib.Source()}}} // @source(same)
	lib.Sink(d.scan()[0].Name)                               // @sink(same)
}

func DirectC() {
	d := &db{rows: []row{{Key: lib.Source(), Name: "seed"}}} // @source(directc)
	lib.Sink(d.rows[0].Name)                                 // @sink(directc_bad)
}

// head puts an element before those of d, so the one that the literal put first is not the first of the result.
func (d *db) head() []row { return append([]row{{Name: "head"}}, d.rows...) }

func ShiftedF() {
	d := &db{rows: []row{{Key: "seed", Name: lib.Source()}}} // @source(shifted)
	lib.Sink(d.head()[1].Name)                               // @sink(shifted)
}

func fill(d *db, out *[]row) { *out = d.rows }

func FilledC() {
	var out []row
	fill(&db{rows: []row{{Key: lib.Source(), Name: "seed"}}}, &out) // @source(filledc)
	lib.Sink(out[0].Name)                                           // @sink(filledc_bad)
}

func FilledF() {
	var out []row
	fill(&db{rows: []row{{Key: "seed", Name: lib.Source()}}}, &out) // @source(filled)
	lib.Sink(out[0].Name)                                           // @sink(filled)
}

func WholeF() {
	d := &db{rows: []row{{Key: lib.Source()}}} // @source(whole)
	lib.SinkAny(d.scan())                      // @sink(whole)
}

func copied(s []string) []string { return append([]string(nil), s...) }

func StringF() {
	all := []string{lib.Source()} // @source(str)
	lib.Sink(copied(all)[0])      // @sink(str)
}

type table struct{ rows [2]row }

func (t *table) scan() [2]row { return t.rows }

func ArrayC() {
	t := &table{rows: [2]row{{Key: lib.Source()}, {Name: "seed"}}} // @source(arrayc)
	lib.Sink(t.scan()[0].Name)                                     // @sink(arrayc_bad)
}

func ArrayF() {
	t := &table{rows: [2]row{{Name: lib.Source()}}} // @source(array)
	lib.Sink(t.scan()[0].Name)                      // @sink(array)
}

// A field whose name is not ASCII is a field like any other.
type named struct{ Name, 名前 string }

type book struct{ rows []named }

func (b *book) scan() []named { return b.rows }

func NonASCIIC() {
	b := &book{rows: []named{{名前: lib.Source(), Name: "seed"}}} // @source(nonasciic)
	lib.Sink(b.scan()[0].Name)                                  // @sink(nonasciic_bad)
}

func NonASCIIF() {
	b := &book{rows: []named{{名前: lib.Source(), Name: "seed"}}} // @source(nonascii)
	lib.Sink(b.scan()[0].名前)                                    // @sink(nonascii)
}
