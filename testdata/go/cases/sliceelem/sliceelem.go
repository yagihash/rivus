// Package sliceelem: a slice of records that crosses a call keeps the fields of its elements apart. What a callee put in
// the Key of an element is read by the Key of an element of the result, not by its Qty (the shape of the programs that
// scan a table into []Row, add a row with a helper, or repack the rows).
package sliceelem

import (
	"archive/zip"

	"example.com/cases/lib"
)

type Row struct {
	Key string
	Qty string
}

// scan returns the rows made from the entries: Key from the name of the entry, Qty fixed.
func scan(zr *zip.Reader) []Row {
	var rows []Row
	for _, file := range zr.File {
		rows = append(rows, Row{Key: file.Name, Qty: "fixed"}) // @source(scan)
	}
	return rows
}

func ScanKey(zr *zip.Reader) {
	for _, r := range scan(zr) {
		lib.Sink(r.Key) // @sink(scan)
	}
}

func ScanQty(zr *zip.Reader) {
	for _, r := range scan(zr) {
		lib.Sink(r.Qty) // @sink(none)
	}
}

func ScanIndexQty(zr *zip.Reader) {
	rows := scan(zr)
	if len(rows) > 0 {
		lib.Sink(rows[0].Qty) // @sink(none)
	}
}

// add returns the slice with a row more: what the caller's slice held comes back as it was.
func add(rows []Row, r Row) []Row { return append(rows, r) }

func AddKey(zr *zip.Reader) {
	var rows []Row
	for _, file := range zr.File {
		rows = add(rows, Row{Key: file.Name, Qty: "fixed"}) // @source(add)
	}
	for _, r := range rows {
		lib.Sink(r.Key) // @sink(add)
	}
}

func AddQty(zr *zip.Reader) {
	var rows []Row
	for _, file := range zr.File {
		rows = add(rows, Row{Key: file.Name, Qty: "fixed"}) // @source(addqty)
	}
	for _, r := range rows {
		lib.Sink(r.Qty) // @sink(none)
	}
}

// repack makes a new slice from the rows it was given, field by field.
func repack(rows []Row) []Row {
	out := make([]Row, 0, len(rows))
	for _, r := range rows {
		out = append(out, Row{Key: r.Key, Qty: r.Qty})
	}
	return out
}

func RepackKey(zr *zip.Reader) {
	for _, r := range repack(scan2(zr)) {
		lib.Sink(r.Key) // @sink(repack)
	}
}

func RepackQty(zr *zip.Reader) {
	for _, r := range repack(scan2(zr)) {
		lib.Sink(r.Qty) // @sink(none)
	}
}

func scan2(zr *zip.Reader) []Row {
	var rows []Row
	for _, file := range zr.File {
		rows = append(rows, Row{Key: file.Name, Qty: "fixed"}) // @source(repack)
	}
	return rows
}

// pass returns the slice it was given.
func pass(rows []Row) []Row { return rows }

func PassKey(zr *zip.Reader) {
	for _, r := range pass(scan3(zr)) {
		lib.Sink(r.Key) // @sink(pass)
	}
}

func PassQty(zr *zip.Reader) {
	for _, r := range pass(scan3(zr)) {
		lib.Sink(r.Qty) // @sink(none)
	}
}

func scan3(zr *zip.Reader) []Row {
	var rows []Row
	for _, file := range zr.File {
		rows = append(rows, Row{Key: file.Name, Qty: "fixed"}) // @source(pass)
	}
	return rows
}
