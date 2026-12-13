// Package modelcell: what a model writes into a cell of a container (`to: arg0[]`) is still in the container after the
// container is moved or assigned, whether the call was given the container or a pointer to its variable.
package modelcell

import "example.com/cases/lib"

func ViaSlice() {
	m := []string{}
	lib.PutCell(m, lib.Source()) // @source(slice)
	m2 := m
	for _, v := range m2 {
		lib.Sink(v) // @sink(slice)
	}
}

func ViaPointer() {
	m := []string{}
	lib.PutCellPtr(&m, lib.Source()) // @source(ptr)
	m2 := m
	for _, v := range m2 {
		lib.Sink(v) // @sink(ptr)
	}
}

func ViaPointerAssigned() {
	var m []string
	lib.PutCellPtr(&m, lib.Source()) // @source(ptr-assign)
	var m2 []string
	m2 = m
	lib.Sink(m2[0]) // @sink(ptr-assign)
}

func ViaPointerNotMoved() {
	m := []string{}
	lib.PutCellPtr(&m, lib.Source()) // @source(ptr-read)
	for _, v := range m {
		lib.Sink(v) // @sink(ptr-read)
	}
}

func ViaMap() {
	m := map[string]string{}
	lib.PutCellMap(m, lib.Source()) // @source(map)
	m2 := m
	for _, v := range m2 {
		lib.Sink(v) // @sink(map)
	}
}

func ViaMapPointer() {
	m := map[string]string{}
	lib.PutCellMapPtr(&m, lib.Source()) // @source(map-ptr)
	m2 := m
	for _, v := range m2 {
		lib.Sink(v) // @sink(map-ptr)
	}
}

// Controls: what is put is not tainted.
func CleanViaPointer() {
	m := []string{}
	lib.PutCellPtr(&m, "a")
	m2 := m
	for _, v := range m2 {
		lib.Sink(v) // @sink(none)
	}
}

func CleanViaSlice() {
	m := []string{}
	lib.PutCell(m, "a")
	m2 := m
	for _, v := range m2 {
		lib.Sink(v) // @sink(none)
	}
}
