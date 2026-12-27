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

func main() {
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
