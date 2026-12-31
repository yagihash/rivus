// Package elemifaceimplslimit: a method with as many implementations as are asked what they return, and one with more.
package elemifaceimplslimit

import "example.com/cases/lib"

type meta struct{ m map[string]string }

func (x *meta) set(k, v string) { x.m[k] = v }

func fresh() *meta { return &meta{map[string]string{}} }

// As many implementations as are followed.
type nodeA interface{ metaA() *meta }

type tA0 struct{ mt *meta }

func (x *tA0) metaA() *meta { return x.mt }

type tA1 struct{ mt *meta }

func (x *tA1) metaA() *meta { return x.mt }

type tA2 struct{ mt *meta }

func (x *tA2) metaA() *meta { return x.mt }

type tA3 struct{ mt *meta }

func (x *tA3) metaA() *meta { return x.mt }

type tA4 struct{ mt *meta }

func (x *tA4) metaA() *meta { return x.mt }

type tA5 struct{ mt *meta }

func (x *tA5) metaA() *meta { return x.mt }

type tA6 struct{ mt *meta }

func (x *tA6) metaA() *meta { return x.mt }

type tA7 struct{ mt *meta }

func (x *tA7) metaA() *meta { return x.mt }

func AtLimit() {
	all := []nodeA{&tA0{fresh()}, &tA1{fresh()}, &tA2{fresh()}, &tA3{fresh()}, &tA4{fresh()}, &tA5{fresh()}, &tA6{fresh()}, &tA7{fresh()}}
	all[0].metaA().set("k", lib.Source()) // @source(at)
	lib.Sink(all[0].metaA().m["k"])       // @sink(at)
}

// One more than that.
type nodeB interface{ metaB() *meta }

type tB0 struct{ mt *meta }

func (x *tB0) metaB() *meta { return x.mt }

type tB1 struct{ mt *meta }

func (x *tB1) metaB() *meta { return x.mt }

type tB2 struct{ mt *meta }

func (x *tB2) metaB() *meta { return x.mt }

type tB3 struct{ mt *meta }

func (x *tB3) metaB() *meta { return x.mt }

type tB4 struct{ mt *meta }

func (x *tB4) metaB() *meta { return x.mt }

type tB5 struct{ mt *meta }

func (x *tB5) metaB() *meta { return x.mt }

type tB6 struct{ mt *meta }

func (x *tB6) metaB() *meta { return x.mt }

type tB7 struct{ mt *meta }

func (x *tB7) metaB() *meta { return x.mt }

type tB8 struct{ mt *meta }

func (x *tB8) metaB() *meta { return x.mt }

func Over() {
	all := []nodeB{&tB0{fresh()}, &tB1{fresh()}, &tB2{fresh()}, &tB3{fresh()}, &tB4{fresh()}, &tB5{fresh()}, &tB6{fresh()}, &tB7{fresh()}, &tB8{fresh()}}
	all[0].metaB().set("k", lib.Source()) // @source(over)
	lib.Sink(all[0].metaB().m["k"])       // @sink(none)
}

// Past the limit, every implementation returns the address of a package variable.
var held = meta{map[string]string{}}

type nodeC interface{ metaC() *meta }

type tC0 struct{}

func (tC0) metaC() *meta { return &held }

type tC1 struct{}

func (tC1) metaC() *meta { return &held }

type tC2 struct{}

func (tC2) metaC() *meta { return &held }

type tC3 struct{}

func (tC3) metaC() *meta { return &held }

type tC4 struct{}

func (tC4) metaC() *meta { return &held }

type tC5 struct{}

func (tC5) metaC() *meta { return &held }

type tC6 struct{}

func (tC6) metaC() *meta { return &held }

type tC7 struct{}

func (tC7) metaC() *meta { return &held }

type tC8 struct{}

func (tC8) metaC() *meta { return &held }

func OverGlobal() {
	all := []nodeC{tC0{}, tC1{}, tC2{}, tC3{}, tC4{}, tC5{}, tC6{}, tC7{}, tC8{}}
	all[0].metaC().set("k", lib.Source()) // @source(global)
	lib.Sink(held.m["k"])                 // @sink(none)
}

// Past the limit, every implementation returns an interface value held in an element.
type setter interface{ put(v string) }

type box struct{ v string }

func (b *box) put(v string) { b.v = v }

type nodeD interface{ kid() setter }

type tD0 struct{ kids []setter }

func (x *tD0) kid() setter { return x.kids[0] }

type tD1 struct{ kids []setter }

func (x *tD1) kid() setter { return x.kids[0] }

type tD2 struct{ kids []setter }

func (x *tD2) kid() setter { return x.kids[0] }

type tD3 struct{ kids []setter }

func (x *tD3) kid() setter { return x.kids[0] }

type tD4 struct{ kids []setter }

func (x *tD4) kid() setter { return x.kids[0] }

type tD5 struct{ kids []setter }

func (x *tD5) kid() setter { return x.kids[0] }

type tD6 struct{ kids []setter }

func (x *tD6) kid() setter { return x.kids[0] }

type tD7 struct{ kids []setter }

func (x *tD7) kid() setter { return x.kids[0] }

type tD8 struct{ kids []setter }

func (x *tD8) kid() setter { return x.kids[0] }

func OverElem() {
	all := []nodeD{&tD0{[]setter{&box{}}}, &tD1{[]setter{&box{}}}, &tD2{[]setter{&box{}}}, &tD3{[]setter{&box{}}}, &tD4{[]setter{&box{}}}, &tD5{[]setter{&box{}}}, &tD6{[]setter{&box{}}}, &tD7{[]setter{&box{}}}, &tD8{[]setter{&box{}}}}
	all[0].kid().put(lib.Source())  // @source(elem)
	lib.Sink(all[0].kid().(*box).v) // @sink(none)
}
