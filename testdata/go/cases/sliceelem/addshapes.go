// add with the slice and the row at other places (no loop, an index, a range): a Qty that was never tainted stays clean in every shape.

package sliceelem

import (
	"archive/zip"

	"example.com/cases/lib"
)

func AddIndexQty(zr *zip.Reader) {
	var rows []Row
	rows = add(rows, Row{Key: zr.File[0].Name, Qty: "fixed"}) // @source(addq)
	lib.Sink(rows[0].Qty)                                     // @sink(none)
}

func AddRangeQty(zr *zip.Reader) {
	var rows []Row
	rows = add(rows, Row{Key: zr.File[0].Name, Qty: "fixed"}) // @source(addq)
	for _, r := range rows {
		lib.Sink(r.Qty) // @sink(none)
	}
}

func AddLoopIndexQty(zr *zip.Reader) {
	var rows []Row
	for _, file := range zr.File {
		rows = add(rows, Row{Key: file.Name, Qty: "fixed"}) // @source(addq)
	}
	lib.Sink(rows[0].Qty) // @sink(none)
}

func AppendRangeQty(zr *zip.Reader) {
	var rows []Row
	for _, file := range zr.File {
		rows = append(rows, Row{Key: file.Name, Qty: "fixed"}) // @source(addq)
	}
	for _, r := range rows {
		lib.Sink(r.Qty) // @sink(none)
	}
}
