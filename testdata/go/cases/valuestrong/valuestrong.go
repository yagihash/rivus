// Package valuestrong: a field of a struct that is held by value, overwritten, takes away what the struct was stored with
// whole (a parameter that a caller passed by value), for the reads of that field only. Each case that breaks one condition of it
// keeps its flow (internal/taint/strong.go, placeRead).
package valuestrong

import "example.com/cases/lib"

type Inner struct{ X, Y string }

type Doc struct {
	Author, Title string
	In            Inner
	Arr           [2]string
	Tags          []string
	Ptr           *Inner
	M             map[string]string
	Any           any
}

func over(d Doc) {
	d.Author = "editor"
	lib.Sink(d.Author)
}

func Over() { over(Doc{Author: lib.Source()}) } // no flow

func overNested(d Doc) {
	d.In.X = "k"
	lib.Sink(d.In.X)
}

func OverNested() { overNested(Doc{In: Inner{X: lib.Source()}}) } // no flow

func overAbove(d Doc) {
	d.In = Inner{}
	lib.Sink(d.In.X)
}

func OverAbove() { overAbove(Doc{In: Inner{X: lib.Source()}}) } // no flow

func overArray(d Doc, a [2]string) {
	d.Arr = a
	got := d.Arr
	lib.Sink(got[0])
}

func OverArray() { overArray(Doc{Arr: [2]string{lib.Source(), ""}}, [2]string{}) } // no flow

func overBoth(d Doc, c bool) {
	if c {
		d.Author = "a"
	} else {
		d.Author = "b"
	}
	lib.Sink(d.Author)
}

func OverBoth(c bool) { overBoth(Doc{Author: lib.Source()}, c) } // no flow

// the same, where the value is stored whole in the function that overwrites it
func ranged(all []Doc) {
	for _, d := range all {
		d.Author = "editor"
		lib.Sink(d.Author)
	}
}

func Ranged() { ranged([]Doc{{Author: lib.Source()}}) } // no flow

func rangedOther(all []Doc) {
	for _, d := range all {
		d.Author = "editor"
		lib.Sink(d.Title) // @sink(rangedOther)
	}
}

func RangedOther() { rangedOther([]Doc{{Title: lib.Source()}}) } // @source(rangedOther)

func other(d Doc) {
	d.Author = "editor"
	lib.Sink(d.Title) // @sink(other)
}

func Other() { other(Doc{Title: lib.Source()}) } // @source(other)

func before(d Doc) {
	lib.Sink(d.Author) // @sink(before)
	d.Author = "editor"
}

func Before() { before(Doc{Author: lib.Source()}) } // @source(before)

func branch(d Doc, c bool) {
	if c {
		d.Author = "editor"
	}
	lib.Sink(d.Author) // @sink(branch)
}

func Branch(c bool) { branch(Doc{Author: lib.Source()}, c) } // @source(branch)

func loop(d Doc, n int) {
	for i := 0; i < n; i++ {
		lib.Sink(d.Author) // @sink(loop)
		d.Author = "editor"
	}
}

func Loop() { loop(Doc{Author: lib.Source()}, 2) } // @source(loop)

func appendTo(d Doc) {
	d.Author = d.Author + "!"
	lib.Sink(d.Author) // @sink(append)
}

func Append() { appendTo(Doc{Author: lib.Source()}) } // @source(append)

func address(d Doc) {
	p := &d
	d.Author = "editor"
	p.Author = lib.Source() // @source(address)
	lib.Sink(d.Author)      // @sink(address)
}

func Address() { address(Doc{}) }

func addressRead(d Doc) {
	p := &d
	lib.Sink(p.Author) // @sink(addressRead)
	d.Author = "editor"
}

func AddressRead() { addressRead(Doc{Author: lib.Source()}) } // @source(addressRead)

func captured(d Doc) {
	set := func() { d.Author = lib.Source() } // @source(captured)
	d.Author = "editor"
	set()
	lib.Sink(d.Author) // @sink(captured)
}

func Captured() { captured(Doc{}) }

func mayPanic() {}

func deferred(d Doc) {
	defer func() { lib.Sink(d.Author) }() // @sink(deferred)
	mayPanic()
	d.Author = "editor"
}

func Deferred() { deferred(Doc{Author: lib.Source()}) } // @source(deferred)

func deferredArg(d Doc) {
	defer lib.Sink(d.Author) // @sink(deferredArg)
	d.Author = "editor"
}

func DeferredArg() { deferredArg(Doc{Author: lib.Source()}) } // @source(deferredArg)

func pointer(d *Doc, c bool) {
	if c {
		d.Author = "editor"
	}
	lib.Sink(d.Author) // @sink(pointer)
}

func Pointer(c bool) { pointer(&Doc{Author: lib.Source()}, c) } // @source(pointer)

// the pointer is loaded before the field is given another one: what it points to is not overwritten
func oldPointer(d Doc) {
	p := d.Ptr
	d.Ptr = &Inner{}
	lib.Sink(p.X) // @sink(oldPointer)
}

func OldPointer() { oldPointer(Doc{Ptr: &Inner{X: lib.Source()}}) } // @source(oldPointer)

func oldSlice(d Doc) {
	t := d.Tags
	d.Tags = nil
	lib.Sink(t[0]) // @sink(oldSlice)
}

func OldSlice() { oldSlice(Doc{Tags: []string{lib.Source()}}) } // @source(oldSlice)

func copied(d Doc) {
	c := d
	d.Author = "editor"
	lib.Sink(c.Author) // @sink(copied)
}

func Copied() { copied(Doc{Author: lib.Source()}) } // @source(copied)

func oneElement(d Doc) {
	d.Arr[0] = "k"
	lib.Sink(d.Arr[1]) // @sink(element)
}

func OneElement() { oneElement(Doc{Arr: [2]string{"", lib.Source()}}) } // @source(element)

func oldMap(d Doc) {
	m := d.M
	d.M = nil
	lib.Sink(m["k"]) // @sink(oldMap)
}

func OldMap() { oldMap(Doc{M: map[string]string{"k": lib.Source()}}) } // @source(oldMap)

func oldInterface(d Doc) {
	v := d.Any
	d.Any = nil
	lib.Sink(v.(*Inner).X) // @sink(oldInterface)
}

func OldInterface() { oldInterface(Doc{Any: &Inner{X: lib.Source()}}) } // @source(oldInterface)

// the struct is copied while it holds the old pointer
func oldNested(d Doc) {
	c := d
	d.Ptr = nil
	lib.Sink(c.Ptr.X) // @sink(oldNested)
}

func OldNested() { oldNested(Doc{Ptr: &Inner{X: lib.Source()}}) } // @source(oldNested)

func fill(d *Doc) { d.Title = "t" }

// other code has the address, and the field is overwritten by name after it ran
func overAfterFill(d Doc) {
	fill(&d)
	d.Author = "editor"
	lib.Sink(d.Author)
}

func OverAfterFill() { overAfterFill(Doc{Author: lib.Source()}) } // no flow

func refill(d *Doc) {
	d.Author = lib.Source() // @source(refill)
}

// a call after the overwrite writes the field again
func refillAfter(d Doc) {
	d.Author = "editor"
	refill(&d)
	lib.Sink(d.Author) // @sink(refill)
}

func RefillAfter() { refillAfter(Doc{}) }

func setAuthor(d *Doc) { d.Author = "editor" }

func overByCall(d Doc) {
	setAuthor(&d)
	lib.Sink(d.Author)
}

func OverByCall() { overByCall(Doc{Author: lib.Source()}) } // no flow
