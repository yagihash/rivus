// Package aliasmethod: a model whose alias flow names an argument of a method counts it as every other flow does, the receiver not
// being an argument: a write through the result reaches that argument, and not the receiver.
package aliasmethod

import "example.com/cases/lib"

func MethodArg0() {
	k, p := &lib.Keeper{}, &lib.Pocket{}
	k.Keep(p).V = lib.Source() // @source(arg0)
	lib.Sink(p.V)              // @sink(arg0)
	lib.Sink(k.Own.V)          // @sink(none)
}

func MethodArg1() {
	k, a, b := &lib.Keeper{}, &lib.Pocket{}, &lib.Pocket{}
	k.Second(a, b).V = lib.Source() // @source(arg1)
	lib.Sink(b.V)                   // @sink(arg1)
	lib.Sink(a.V)                   // @sink(none)
	lib.Sink(k.Own.V)               // @sink(none)
}

func Function() {
	p := &lib.Pocket{}
	lib.KeepPocket(p).V = lib.Source() // @source(fn)
	lib.Sink(p.V)                      // @sink(fn)
}

func Receiver() {
	p := &lib.Pocket{}
	p.Self().V = lib.Source() // @source(recv)
	lib.Sink(p.V)             // @sink(recv)
}

func Interface() {
	i, p := lib.NewKeeperI(), &lib.Pocket{}
	i.KeepI(p).V = lib.Source() // @source(iface)
	lib.Sink(p.V)               // @sink(iface)
}

// A write through the result of a method's value never reaches the receiver that the value holds.
func MethodValue() {
	k, p := &lib.Keeper{}, &lib.Pocket{}
	keep := k.Keep
	keep(p).V = lib.Source()
	lib.Sink(k.Own.V) // @sink(none)
}

func MethodExpression() {
	k, p := &lib.Keeper{}, &lib.Pocket{}
	(*lib.Keeper).Keep(k, p).V = lib.Source()
	lib.Sink(k.Own.V) // @sink(none)
}

// The cells of the values of the argument, not the whole of it: a key is not written.
func ValueCells() {
	k, m := &lib.Keeper{}, map[string]string{"a": ""}
	k.View(m)["a"] = lib.Source() // @source(cells)
	lib.Sink(m["a"])              // @sink(cells)
	for key := range m {
		lib.Sink(key) // @sink(none)
	}
}

func InterfaceParam(i lib.KeeperI) {
	p := &lib.Pocket{}
	i.KeepI(p).V = lib.Source() // @source(ifaceparam)
	lib.Sink(p.V)               // @sink(ifaceparam)
}
