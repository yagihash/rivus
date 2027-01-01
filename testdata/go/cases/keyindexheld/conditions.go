package keyindexheld

import (
	"encoding/json"
	"unsafe"

	"example.com/cases/lib"
)

// Each function here gives the cells of a type up by one way of holding an address only (keyindex_heldaddr.go).

// No case here calls its rename: the types are given up for a write anywhere in the program, and a call would hand the value to
// code that is not seen, which carries it to the read by itself.

type JSONElemElem struct{ Tag, V string }

type JSONElem struct{ ts []JSONElemElem }

func (d *JSONElem) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].Tag == tag {
			return i
		}
	}
	return -1
}

func (d *JSONElem) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].V = v
	}
}

func (d *JSONElem) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].V
	}
	return ""
}

// a pointer to an element is converted to an interface: a write through it is no store
func (d *JSONElem) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		_ = json.Unmarshal([]byte(`{"Tag":"`+to+`"}`), &d.ts[i])
	}
}

func ViaJSONF() {
	d := &JSONElem{}
	d.ts = append(d.ts, JSONElemElem{Tag: "a"})
	d.put("a", lib.Source()) // @source(json)
	lib.Sink(d.get("b"))     // @sink(json)
}

type JSONSliceElem struct{ Tag, V string }

type JSONSlice struct{ ts []JSONSliceElem }

func (d *JSONSlice) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].Tag == tag {
			return i
		}
	}
	return -1
}

func (d *JSONSlice) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].V = v
	}
}

func (d *JSONSlice) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].V
	}
	return ""
}

// a pointer to the slice is converted
func (d *JSONSlice) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		_ = i
		_ = json.Unmarshal([]byte(`[{"Tag":"`+to+`"}]`), &d.ts)
	}
}

func ViaJSONSliceF() {
	d := &JSONSlice{}
	d.ts = append(d.ts, JSONSliceElem{Tag: "a"})
	d.put("a", lib.Source()) // @source(jsonslice)
	lib.Sink(d.get("b"))     // @sink(jsonslice)
}

type UnsafeElem struct{ tag, v string }

type Unsafe struct{ ts []UnsafeElem }

func (d *Unsafe) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Unsafe) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Unsafe) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

// a pointer to an element is converted to unsafe.Pointer
func (d *Unsafe) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		p := unsafe.Pointer(&d.ts[i])
		*(*string)(p) = to
	}
}

func ViaUnsafeF() {
	d := &Unsafe{}
	d.ts = append(d.ts, UnsafeElem{tag: "a"})
	d.put("a", lib.Source()) // @source(unsafe)
	lib.Sink(d.get("b"))     // @sink(unsafe)
}

type StoredElem struct{ tag, v string }

type Stored struct{ ts []StoredElem }

func (d *Stored) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Stored) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Stored) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

type storedHolder struct{ p *StoredElem }

// the address is stored as a value
func (d *Stored) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		h := &storedHolder{}
		h.p = &d.ts[i]
		h.p.tag = to
	}
}

func ViaStoredF() {
	d := &Stored{}
	d.ts = append(d.ts, StoredElem{tag: "a"})
	d.put("a", lib.Source()) // @source(stored)
	lib.Sink(d.get("b"))     // @sink(stored)
}

type CopiedElem struct{ tag, v string }

type Copied struct{ ts []CopiedElem }

func (d *Copied) byTag(tag string) int {
	for i := 0; i < len(d.ts); i++ {
		if d.ts[i].tag == tag {
			return i
		}
	}
	return -1
}

func (d *Copied) put(tag, v string) {
	if i := d.byTag(tag); i >= 0 {
		d.ts[i].v = v
	}
}

func (d *Copied) get(tag string) string {
	if i := d.byTag(tag); i >= 0 {
		return d.ts[i].v
	}
	return ""
}

type copiedHolder struct{ p *CopiedElem }

// the address is taken by a phi (a variable that is one of two addresses) before it is held
func (d *Copied) rename(from, to string) {
	if i := d.byTag(from); i >= 0 {
		p := &d.ts[i]
		if i > 0 {
			p = &d.ts[0]
		}
		h := &copiedHolder{}
		h.p = p
		h.p.tag = to
	}
}

func ViaCopyF() {
	d := &Copied{}
	d.ts = append(d.ts, CopiedElem{tag: "a"})
	d.put("a", lib.Source()) // @source(copied)
	lib.Sink(d.get("b"))     // @sink(copied)
}
