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
	for _, v := range lib.CopyMap(m) {
		lib.Sink(v) // @sink(val)
	}
}

// A value of the argument is not a key of the copy: no flow.
func CopyValueNotKey() {
	m := map[string]string{"k": lib.Source()}
	for k := range lib.CopyMap(m) {
		lib.Sink(k) // @sink(none)
	}
}

// A key of the argument is a key of the copy: a flow.
func CopyKey() {
	m := map[string]string{lib.Source(): "v"} // @source(key)
	for k := range lib.CopyMap(m) {
		lib.Sink(k) // @sink(key)
	}
}

// A key of the argument is not a value of the copy: no flow.
func CopyKeyNotValue() {
	m := map[string]string{lib.Source(): "v"}
	for _, v := range lib.CopyMap(m) {
		lib.Sink(v) // @sink(none)
	}
}

// maps.Clone is modelled the same way (internal/model/builtin/go-stdlib.yaml).
func CloneValue() {
	m := map[string]string{"k": lib.Source()} // @source(cloneval)
	for _, v := range maps.Clone(m) {
		lib.Sink(v) // @sink(cloneval)
	}
}

func CloneKey() {
	m := map[string]string{lib.Source(): "v"} // @source(clonekey)
	for k := range maps.Clone(m) {
		lib.Sink(k) // @sink(clonekey)
	}
}

func CloneKeyNotValue() {
	m := map[string]string{lib.Source(): "v"}
	for _, v := range maps.Clone(m) {
		lib.Sink(v) // @sink(none)
	}
}

func CloneValueNotKey() {
	m := map[string]string{"k": lib.Source()}
	for k := range maps.Clone(m) {
		lib.Sink(k) // @sink(none)
	}
}
