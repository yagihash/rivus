// Package sliceparam: a function that adds a record to a slice that it was given (a field of its receiver or a pointer to a
// slice) keeps the fields of the record apart: a read of the Qty of an element does not find what was put in its Key.
package sliceparam

import (
	"archive/zip"
	"encoding/json"

	"example.com/cases/lib"
)

type Row struct {
	Key string
	Qty string
}

type Dest struct{ rows []Row }

func (d *Dest) put(r Row) { d.rows = append(d.rows, r) }

func PutKey(zr *zip.Reader) {
	d := &Dest{}
	for _, file := range zr.File {
		d.put(Row{Key: file.Name, Qty: "fixed"}) // @source(putkey)
	}
	for _, r := range d.rows {
		lib.Sink(r.Key) // @sink(putkey)
	}
}

func PutQty(zr *zip.Reader) {
	d := &Dest{}
	for _, file := range zr.File {
		d.put(Row{Key: file.Name, Qty: "fixed"}) // @source(putqty)
	}
	for _, r := range d.rows {
		lib.Sink(r.Qty) // @sink(none)
	}
}

func PutIndexQty(zr *zip.Reader) {
	d := &Dest{}
	d.put(Row{Key: zr.File[0].Name, Qty: "fixed"}) // @source(putidx)
	lib.Sink(d.rows[0].Qty)                        // @sink(none)
}

func fill(dst *[]Row, r Row) { *dst = append(*dst, r) }

func FillKey(zr *zip.Reader) {
	var rows []Row
	for _, file := range zr.File {
		fill(&rows, Row{Key: file.Name, Qty: "fixed"}) // @source(fillkey)
	}
	for _, r := range rows {
		lib.Sink(r.Key) // @sink(fillkey)
	}
}

func FillQty(zr *zip.Reader) {
	var rows []Row
	for _, file := range zr.File {
		fill(&rows, Row{Key: file.Name, Qty: "fixed"}) // @source(fillqty)
	}
	for _, r := range rows {
		lib.Sink(r.Qty) // @sink(none)
	}
}

// mix gives the record back through a round trip of json: the fields are not kept apart (a model carries all into one cell).
func mix(r Row) Row {
	var out Row
	b, _ := json.Marshal(r)
	_ = json.Unmarshal(b, &out)
	return out
}

func h(dst *[]Row, r Row) { *dst = append(*dst, mix(r)) }
func g(dst *[]Row, r Row) { h(dst, r) }

// A callee that does not keep the shape, wrapped once: the Key reaches the Qty, as it does when h is called directly.
func WrapQty(zr *zip.Reader) {
	var rows []Row
	for _, file := range zr.File {
		g(&rows, Row{Key: file.Name, Qty: "fixed"}) // @source(wrap)
	}
	for _, r := range rows {
		lib.Sink(r.Qty) // @sink(wrap)
	}
}
