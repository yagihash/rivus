// Package fieldptr: a pointer copied into a field, an element of a slice, or an interface, and a write through the copy that is
// read from the original variable. A function whose name ends in F must find the flow; one that ends in C has no flow.
package fieldptr

import "example.com/cases/lib"

type St struct{ Last string }
type H struct{ St *St }

type Taker interface{ Take(string) }

func (s *St) Take(v string) { s.Last = v }

func FieldF() {
	st := &St{}
	h := &H{St: st}
	h.St.Last = lib.Source()
	lib.SinkAny(st.Last)
}

func FieldC() {
	st := &St{}
	other := &St{}
	h := &H{St: other}
	h.St.Last = lib.Source()
	lib.SinkAny(st.Last)
}

func SliceF() {
	st := &St{}
	xs := []Taker{st}
	xs[0].Take(lib.Source())
	lib.SinkAny(st.Last)
}

func SliceC() {
	st := &St{}
	other := &St{}
	xs := []Taker{other}
	xs[0].Take(lib.Source())
	lib.SinkAny(st.Last)
}

type Store struct{ DB *St }

func (s Store) Put(v string) { s.DB.Take(v) }

func ValueRecvF() {
	db := &St{}
	Store{DB: db}.Put(lib.Source())
	lib.SinkAny(db.Last)
}

func ValueRecvC() {
	db := &St{}
	Store{DB: &St{}}.Put(lib.Source())
	lib.SinkAny(db.Last)
}

func PtrSliceF() {
	st := &St{}
	xs := []*St{st}
	xs[0].Last = lib.Source()
	lib.SinkAny(st.Last)
}

func PtrSliceCallF() {
	st := &St{}
	xs := []*St{st}
	xs[0].Take(lib.Source())
	lib.SinkAny(st.Last)
}

type HI struct{ T Taker }

func IfaceFieldF() {
	st := &St{}
	h := &HI{T: st}
	h.T.Take(lib.Source())
	lib.SinkAny(st.Last)
}

func FieldCallF() {
	st := &St{}
	h := &H{St: st}
	h.St.Take(lib.Source())
	lib.SinkAny(st.Last)
}

func ValueRecv2F() {
	db := &St{}
	s := Store{DB: db}
	s.Put(lib.Source())
	lib.SinkAny(db.Last)
}

func SliceVarF() {
	st := &St{}
	var xs []Taker
	xs = append(xs, st)
	xs[0].Take(lib.Source())
	lib.SinkAny(st.Last)
}

func MakeSliceF() {
	st := &St{}
	xs := make([]Taker, 1)
	xs[0] = st
	xs[0].Take(lib.Source())
	lib.SinkAny(st.Last)
}

func fanout(v string, rs []Taker) {
	for _, x := range rs {
		x.Take(v)
	}
}

func FanoutF() {
	a, b := &St{}, &St{}
	rs := []Taker{b, a}
	fanout(lib.Source(), rs)
	lib.SinkAny(a.Last)
}

type Row struct {
	Qty  int
	Name string
}

type DB struct{ rows []Row }

func (d *DB) Insert(r Row) { d.rows = append(d.rows, r) }
func (d *DB) Scan() []Row  { return d.rows }

type Rec struct {
	Qty  int
	Name string
}

type DBStore struct{ DB *DB }

func (s *DBStore) Take(r Rec) { s.DB.Insert(Row{Qty: r.Qty, Name: r.Name}) }

type Agg struct{ Sum int }

func (a *Agg) Take(r Rec) { a.Sum += r.Qty }

type RecTaker interface{ Take(Rec) }

func fanRec(r Rec, rs []RecTaker) {
	for _, x := range rs {
		x.Take(r)
	}
}

func StoreF() {
	db := &DB{}
	rs := []RecTaker{&DBStore{DB: db}}
	fanRec(Rec{Name: lib.Source()}, rs)
	for _, row := range db.Scan() {
		lib.SinkAny(row.Name)
	}
}

func StoreAggF() {
	db, agg := &DB{}, &Agg{}
	rs := []RecTaker{&DBStore{DB: db}, agg}
	fanRec(Rec{Name: lib.Source()}, rs)
	for _, row := range db.Scan() {
		lib.SinkAny(row.Name)
	}
	lib.SinkAny(agg.Sum)
}

func StoreLoopF() {
	db := &DB{}
	rs := []RecTaker{&DBStore{DB: db}}
	for _, r := range []Rec{{Name: lib.Source()}} {
		fanRec(r, rs)
	}
	for _, row := range db.Scan() {
		lib.SinkAny(row.Name)
	}
}

func StoreDirectF() {
	db := &DB{}
	s := &DBStore{DB: db}
	s.Take(Rec{Name: lib.Source()})
	for _, row := range db.Scan() {
		lib.SinkAny(row.Name)
	}
}

func StoreIfaceF() {
	db := &DB{}
	var t RecTaker = &DBStore{DB: db}
	t.Take(Rec{Name: lib.Source()})
	for _, row := range db.Scan() {
		lib.SinkAny(row.Name)
	}
}

func StoreSliceF() {
	db := &DB{}
	rs := []RecTaker{&DBStore{DB: db}}
	rs[0].Take(Rec{Name: lib.Source()})
	for _, row := range db.Scan() {
		lib.SinkAny(row.Name)
	}
}

// The controls of FanoutF, SliceVarF and StoreF: the write goes through the same kind of copy, to a variable that is not the one read.

func FanoutC() {
	a, b := &St{}, &St{}
	rs := []Taker{b}
	fanout(lib.Source(), rs)
	lib.SinkAny(a.Last)
}

func SliceVarC() {
	st := &St{}
	other := &St{}
	var xs []Taker
	xs = append(xs, other)
	xs[0].Take(lib.Source())
	lib.SinkAny(st.Last)
}

func StoreC() {
	db, other := &DB{}, &DB{}
	rs := []RecTaker{&DBStore{DB: other}}
	fanRec(Rec{Name: lib.Source()}, rs)
	for _, row := range db.Scan() {
		lib.SinkAny(row.Name)
	}
}
