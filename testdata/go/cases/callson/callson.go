// Package callson calls libraries that call a method of an object they are given. Each function that is named after
// the method it must reach has one flow, which only the row of the library can follow.
package callson

import (
	"example.com/cases/cases/callson/dep"
	"example.com/cases/lib"
)

type printer struct{}

func (printer) VisitLit(n *dep.LitImpl) { lib.Sink(n.Value) }

func (printer) VisitNum(n *dep.Num) { lib.Sink(n.Value) }

// Stripped reaches VisitLit: LitImpl without the suffix.
func Stripped() {
	n := &dep.LitImpl{Value: lib.Source()}
	n.Accept(printer{})
}

// Unsuffixed reaches VisitNum.
func Unsuffixed() {
	n := &dep.Num{Value: lib.Source()}
	n.Accept(printer{})
}

// Dynamic reaches the methods of each node through the interface.
func Dynamic(v dep.Visitor) {
	var n dep.Node = &dep.LitImpl{Value: lib.Source()}
	n.Accept(v)
}

// Missing calls a node that no method of the visitor is named after.
func Missing() {
	n := &dep.ExtImpl{Value: lib.Source()}
	n.Accept(printer{})
}

type shapes struct{}

func (shapes) VisitCircleImpl(s *dep.CircleImpl) { lib.Sink(s.Value) }

// Whole reaches VisitCircleImpl: the rule takes no suffix away.
func Whole() {
	s := &dep.CircleImpl{Value: lib.Source()}
	s.Accept(shapes{})
}

type money struct{ note string }

func (m money) ValidatorValue() any {
	lib.Sink(m.note)
	return nil
}

// Validated reaches ValidatorValue of the value it gives.
func Validated() {
	dep.Validate(money{note: lib.Source()})
}

type plain struct{ note string }

// NoValue gives a value that has no ValidatorValue.
func NoValue() {
	dep.Validate(plain{note: lib.Source()})
}

type byPointer struct{ note string }

func (p *byPointer) ValidatorValue() any {
	lib.Sink(p.note)
	return nil
}

// ValueOfPointerMethod gives a value that does not have the ValidatorValue of its pointer.
func ValueOfPointerMethod() {
	dep.Validate(byPointer{note: lib.Source()})
}

type logger struct{ prefix string }

func (l *logger) ProcessHook(cmd string) { lib.Sink(l.prefix) }

// Hooked reaches ProcessHook of the hook it adds.
func Hooked(c *dep.Client) {
	c.AddHook(&logger{prefix: lib.Source()})
}

func register(c *dep.Client, h dep.Hook) {
	c.AddHook(h)
}

// Registered reaches ProcessHook through a parameter of the interface type.
func Registered(c *dep.Client) {
	register(c, &logger{prefix: lib.Source()})
}
