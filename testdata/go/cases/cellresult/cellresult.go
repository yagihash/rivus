// Package cellresult: a model that writes to a cell of the result (`to: "result[]"`, `to: "result[k]"`) keeps the keys and
// the values of a copied map apart: a key of the argument is a key of the result, a value a value.
package cellresult

import (
	"maps"

	"example.com/cases/lib"
)

// A value of the argument is a value of the copy: a flow.
func CopyValue() {
	m := map[string]string{"k": lib.Source()} // @source(val)
	c := lib.CopyMap(m)
	for _, v := range c {
		lib.Sink(v) // @sink(val)
	}
}

// A value of the argument is not a key of the copy: no flow.
func CopyValueNotKey() {
	m := map[string]string{"k": lib.Source()}
	c := lib.CopyMap(m)
	for k := range c {
		lib.Sink(k) // @sink(none)
	}
}

// A key of the argument is a key of the copy: a flow.
func CopyKey() {
	m := map[string]string{lib.Source(): "v"} // @source(key)
	c := lib.CopyMap(m)
	for k := range c {
		lib.Sink(k) // @sink(key)
	}
}

// A key of the argument is not a value of the copy: no flow.
func CopyKeyNotValue() {
	m := map[string]string{lib.Source(): "v"}
	c := lib.CopyMap(m)
	for _, v := range c {
		lib.Sink(v) // @sink(none)
	}
}

// A value written to the key cell of the result: a flow that says the elements are not told apart.
func ValueToKey() {
	m := map[string]string{"k": lib.Source()} // @source(v2k)
	c := lib.ValuesAsKeys(m)
	for k := range c {
		lib.Sink(k) // @sink(v2k)
	}
}

// What is not a cell written to the value cell of the result: the same.
func WholeToValue() {
	c := lib.WrapInMap(lib.Source()) // @source(w2v)
	for _, v := range c {
		lib.Sink(v) // @sink(w2v)
	}
}

// maps.Clone is modelled the same way (internal/model/builtin/models/go-stdlib.yaml).
func CloneValue() {
	m := map[string]string{"k": lib.Source()} // @source(cloneval)
	c := maps.Clone(m)
	for _, v := range c {
		lib.Sink(v) // @sink(cloneval)
	}
}

func CloneKey() {
	m := map[string]string{lib.Source(): "v"} // @source(clonekey)
	c := maps.Clone(m)
	for k := range c {
		lib.Sink(k) // @sink(clonekey)
	}
}

func CloneKeyNotValue() {
	m := map[string]string{lib.Source(): "v"}
	c := maps.Clone(m)
	for _, v := range c {
		lib.Sink(v) // @sink(none)
	}
}

func CloneValueNotKey() {
	m := map[string]string{"k": lib.Source()}
	c := maps.Clone(m)
	for k := range c {
		lib.Sink(k) // @sink(none)
	}
}
