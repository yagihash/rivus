package main

import "example.com/cases/lib"

// Each function breaks one condition of the tags of kinds and keeps the others (internal/taint/kindtag.go).

type branchKindFrame struct {
	Kind int
	T    string
}

// the kind is stored in another block than the one that makes the object: it may stay the zero value
func BranchKindF(b bool) {
	var f branchKindFrame
	f.T = lib.Source()
	if b {
		f.Kind = 1
	}
	c := make(chan branchKindFrame, 1)
	c <- f
	g := <-c
	if g.Kind == 0 {
		lib.Sink(g.T)
	}
}

func BranchKindKinds(f branchKindFrame) int {
	if f.Kind == 1 {
		return 1
	}
	return 0
}

type notEqualFrame struct {
	Kind int
	S    string
}

// the arm of `!=` is not the arm of the kind
func NotEqualF() {
	c := make(chan notEqualFrame, 1)
	c <- notEqualFrame{Kind: 1, S: lib.Source()}
	f := <-c
	if f.Kind != 2 {
		lib.Sink(f.S)
	}
}

func NotEqualKinds(f notEqualFrame) int {
	if f.Kind == 1 {
		return 1
	}
	if f.Kind == 2 {
		return 2
	}
	return 0
}

type otherFieldFrame struct {
	Kind  string
	Other string
	T     string
}

// the branch compares another field than the kind: its constant is no kind
func OtherFieldF() {
	c := make(chan otherFieldFrame, 1)
	c <- otherFieldFrame{Kind: "a", Other: "b", T: lib.Source()}
	f := <-c
	if f.Other == "b" {
		lib.Sink(f.T)
	}
}

func OtherFieldKinds(f otherFieldFrame) int {
	if f.Kind == "a" {
		return 1
	}
	if f.Kind == "b" {
		return 2
	}
	return 0
}

type otherObjectFrame struct {
	Kind string
	T    string
}

// the arm reads another value than the one whose kind was compared
func OtherObjectF() {
	c := make(chan otherObjectFrame, 2)
	c <- otherObjectFrame{Kind: "a", T: lib.Source()}
	c <- otherObjectFrame{Kind: "b", T: "x"}
	g := <-c
	f := <-c
	if f.Kind == "b" {
		lib.Sink(g.T)
	}
}

func OtherObjectKinds(f otherObjectFrame) int {
	if f.Kind == "a" {
		return 1
	}
	return 0
}

type heldVarFrame struct {
	Kind string
	T    string
}

type heldVar struct{ p *heldVarFrame }

// the address of the variable is held, and the value is written over through it in the arm
func HeldVarF() {
	c := make(chan heldVarFrame, 2)
	c <- heldVarFrame{Kind: "a", T: "x"}
	c <- heldVarFrame{Kind: "b", T: lib.Source()}
	f := <-c
	h := heldVar{&f}
	if f.Kind == "a" {
		*h.p = <-c
		lib.Sink(f.T)
	}
}

func HeldVarKinds(f heldVarFrame) int {
	if f.Kind == "b" {
		return 1
	}
	return 0
}

type givenVarFrame struct {
	Kind string
	T    string
}

func refill(p *givenVarFrame, c chan givenVarFrame) { *p = <-c }

// the address of the variable is given to a call in the arm, which writes the value over
func GivenVarF() {
	c := make(chan givenVarFrame, 2)
	c <- givenVarFrame{Kind: "a", T: "x"}
	c <- givenVarFrame{Kind: "b", T: lib.Source()}
	f := <-c
	if f.Kind == "a" {
		refill(&f, c)
		lib.Sink(f.T)
	}
}

func GivenVarKinds(f givenVarFrame) int {
	if f.Kind == "b" {
		return 1
	}
	return 0
}

type pointedFrame struct {
	Kind string
	T    string
}

// the value is behind a pointer, and another name of it writes it over in the arm
func PointedF() {
	c := make(chan *pointedFrame, 1)
	p := &pointedFrame{Kind: "a", T: "x"}
	c <- p
	f := <-c
	if f.Kind == "a" {
		rewrite(p, lib.Source())
		lib.Sink(f.T)
	}
}

func rewrite(p *pointedFrame, v string) { *p = pointedFrame{Kind: "b", T: v} }

func PointedKinds(f pointedFrame) int {
	if f.Kind == "b" {
		return 1
	}
	return 0
}

type heldObjectFrame struct {
	Kind int
	T    string
}

type heldObject struct{ p *heldObjectFrame }

// the address of the object is held and another kind written over it through that: the fields stored after are of no known kind
func HeldObjectF() {
	c := make(chan heldObjectFrame, 2)
	c <- heldObjectFrame{Kind: 2}
	var f heldObjectFrame
	f.Kind = 1
	h := heldObject{&f}
	*h.p = <-c
	f.T = lib.Source()
	c <- f
	g := <-c
	if g.Kind == 2 {
		lib.Sink(g.T)
	}
}

func HeldObjectKinds(f heldObjectFrame) int {
	if f.Kind == 1 {
		return 1
	}
	return 0
}

type mapFieldFrame struct {
	Kind int
	M    map[string]string
}

func readMapField(f mapFieldFrame) {
	if f.Kind == 1 {
		lib.Sink(f.M["a"])
	}
}

// what a field refers to is followed by the aliases, which know nothing of tags: a map is not tagged
func MapFieldF() {
	m := map[string]string{}
	var f mapFieldFrame
	f.Kind = 1
	f.M = m
	m["a"] = lib.Source()
	readMapField(f)
}

func MapFieldKinds(f mapFieldFrame) int {
	if f.Kind == 2 {
		return 1
	}
	return 0
}
