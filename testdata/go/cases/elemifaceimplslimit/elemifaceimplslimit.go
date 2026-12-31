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
