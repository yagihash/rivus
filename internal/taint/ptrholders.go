package taint

import (
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Struct values that may hold a pointer (Go).
//
// A struct value that is copied (loaded out of a cell, stored into one) takes the pointers inside it with it, so what is written
// through a pointer in the copy is a write through the pointer in the original (copyOf). A struct whose fields are all plain values
// (numbers, strings) has no pointer to write through, and a copy of it needs no such step: following it only makes summaries bigger.
// The fields that the instructions of the program load and store tell which structs may hold a pointer: one whose field is a pointer,
// a container, an interface, a function, another struct, or a type that has no class.
// An array has no fields: its element type tells, or, for a named type, the elements that the instructions store.

type ptrHolderIndex struct {
	once   sync.Once
	byType map[ir.TypeID]bool
}

// holderType is the type of a struct value, the same for the struct and the pointer to it.
func holderType(t ir.TypeID) ir.TypeID { return ir.TypeID(strings.TrimPrefix(string(t), "*")) }

// mayHoldPointer reports whether a struct value of v's type may hold a pointer.
func (s *state) mayHoldPointer(v *sg.Value) bool {
	if v == nil || v.Type == "" {
		return true
	}
	return s.typeMayHoldPointer(v.Type)
}

// typeMayHoldPointer reports whether a value of the type may carry a pointer in a field, or in an element of an array.
func (s *state) typeMayHoldPointer(t ir.TypeID) bool {
	if elem, ok := arrayElem(t); ok {
		// an array has no fields that say it: its element does (a struct by its fields)
		return strings.HasPrefix(string(elem), "*") || strings.HasPrefix(string(elem), "[]") || strings.HasPrefix(string(elem), "map[") ||
			elem == "any" || strings.HasPrefix(string(elem), "interface") || s.typeMayHoldPointer(elem)
	}
	e := s.eng
	e.holders.once.Do(func() {
		e.holders.byType = map[ir.TypeID]bool{}
		for _, fn := range e.prog.Funcs {
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					if len(in.Args) == 0 || in.Args[0] == nil {
						continue
					}
					var fv *sg.Value
					switch in.Op {
					case ir.OpFieldStore, ir.OpIndexStore: // the value stored is the last operand
						if len(in.Args) > 1 {
							fv = in.Args[len(in.Args)-1]
						}
					case ir.OpFieldLoad:
						if len(in.Dsts) > 0 {
							fv = in.Dsts[0]
						}
					}
					if fv == nil {
						continue
					}
					switch fv.Class {
					case ir.ClassPointer, ir.ClassContainer, ir.ClassInterface, ir.ClassFunc, ir.ClassStruct, ir.ClassOther:
						e.holders.byType[holderType(in.Args[0].Type)] = true
					}
				}
			}
		}
	})
	return e.holders.byType[holderType(t)]
}

// arrayElem is the element type of a Go array type ("[2]*p.T").
func arrayElem(t ir.TypeID) (ir.TypeID, bool) {
	if len(t) < 3 || t[0] != '[' || t[1] < '0' || t[1] > '9' {
		return "", false
	}
	_, elem, ok := strings.Cut(string(t), "]")
	return ir.TypeID(elem), ok
}
