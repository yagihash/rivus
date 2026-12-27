package main

import (
	"sync"

	"example.invalid/depcall"
)

func source() string { return "x" }
func sink(s string)  {}

func directSrc() {
	c := source()
	sink(depcall.DirectSrc(func() string { return c }))
}

func directConst() {
	c := "x"
	sink(depcall.DirectConst(func() string { return c }))
}

func directNone() {
	sink(depcall.DirectNone(func() string { return "x" }))
}

func passedSrc() {
	c := source()
	sink(depcall.PassedSrc(func() string { return c }))
}

func passedConst() {
	c := "x"
	sink(depcall.PassedConst(func() string { return c }))
}

func passedNone() {
	sink(depcall.PassedNone(func() string { return "x" }))
}

func wrappedSrc() {
	c := source()
	sink(depcall.WrappedSrc(func() string { return c }))
}

func wrappedConst() {
	c := "x"
	sink(depcall.WrappedConst(func() string { return c }))
}

func wrappedNone() {
	sink(depcall.WrappedNone(func() string { return "x" }))
}

func dropped() {
	c := source()
	depcall.DirectDrop(func() string { return c })
}

func filled() {
	c := source()
	sink(depcall.Fill(func(p *string) { *p = c }))
}

func each() {
	c := source()
	depcall.Each(func() string { return c })
}

func rowed() {
	c := source()
	sink(depcall.Rowed(func() string { return c }))
}

func std() {
	c := source()
	sink(sync.OnceValue(func() string { return c })())
}

func option() {
	sink(depcall.New(depcall.With(source())).V)
}

func held() {
	sink(depcall.Held(depcall.Hooks{Name: source(), Run: func() string { return "x" }}))
}

func kept() {
	c := source()
	depcall.KeptSrc(func() string { return c })
}

func param(c string) { sink(depcall.DirectParam(func() string { return c })) }

func relay(f func() string) string { return depcall.ForwardSrc(f) }

func relayTwice(f func() string) (s string) {
	func() { s = relay(f) }()
	return
}

func relayConst(f func() string) string { return depcall.ForwardConst(f) }

func forwarded() {
	c := source()
	sink(relayTwice(func() string { return c }))
}

func forwardedConst() {
	c := "x"
	sink(relayConst(func() string { return c }))
}

func spawned() {
	c := source()
	sink(depcall.GoSrc(func() string { return c }))
}

func deferred() {
	c := source()
	sink(depcall.DeferSrc(func() string { return c }))
}

func inner() {
	c := source()
	sink(depcall.InnerSrc(func() string { return c }))
}

func innerConst() {
	c := "x"
	sink(depcall.InnerConst(func() string { return c }))
}

func innerIdle() {
	c := source()
	depcall.InnerIdle(func() string { return c })
}

func hooked() {
	c := source()
	sink(depcall.NewHooked(depcall.WithHook(func() string { return c })))
}

func hookedConst() {
	c := "x"
	sink(depcall.NewHooked(depcall.WithHookConst(func() string { return c })))
}

func hookIdle() {
	c := source()
	sink(depcall.NewHooked(depcall.WithIdle(func() string { return c })))
}

func registered() {
	c := source()
	depcall.Register(func() string { return c })
	sink(depcall.Fire())
}

func named() {
	c := source()
	depcall.Name("a", func() string { return c })
	sink(depcall.Call("a"))
}

func put() {
	c := source()
	depcall.Put(&depcall.Data{Run: func() string { return c }})
	sink(depcall.FirePut())
}

func main() {
	forwarded()
	forwardedConst()
	spawned()
	deferred()
	inner()
	innerConst()
	innerIdle()
	hooked()
	hookedConst()
	hookIdle()
	registered()
	named()
	put()
	directSrc()
	directConst()
	directNone()
	passedSrc()
	passedConst()
	passedNone()
	wrappedSrc()
	wrappedConst()
	wrappedNone()
	dropped()
	filled()
	each()
	rowed()
	std()
	option()
	held()
	kept()
	param(source())
}
