package main

import (
	"maps"
	"slices"
	"strings"
)

type Ctx struct {
	a0    map[int]bool
	a1    map[int]bool
	a2    map[int]bool
	a3    map[int]bool
	a4    map[int]bool
	a5    map[int]bool
	a6    map[int]bool
	a7    map[int]bool
	w     map[int]bool
	spare map[int]bool
}

func newCtx() *Ctx {
	return &Ctx{
		a0:    map[int]bool{},
		a1:    map[int]bool{},
		a2:    map[int]bool{},
		a3:    map[int]bool{},
		a4:    map[int]bool{},
		a5:    map[int]bool{},
		a6:    map[int]bool{},
		a7:    map[int]bool{},
		w:     map[int]bool{},
		spare: map[int]bool{},
	}
}

func each(times int, body func(int)) {
	for i := 0; i < times; i++ {
		body(i)
	}
}

func sum(s map[int]bool) int {
	t := 0
	for v := range s {
		t += v
	}
	return t
}

func drive() {
	c := newCtx()
	c.a0[source(0)] = true
	c.a1[source(1)] = true
	c.a2[source(2)] = true
	c.a3[source(3)] = true
	c.a4[source(4)] = true
	c.a5[source(5)] = true
	c.a6[source(6)] = true
	c.a7[source(7)] = true
	c.w[source(8)] = true
	c.w = map[int]bool{1: true}
	for r := 0; r < 8; r++ {
		f0(c, 12)
	}
	sink(0, sum(c.a0))
	sink(1, sum(c.a1))
	sink(2, sum(c.a2))
	sink(3, sum(c.a3))
	sink(4, sum(c.a4))
	sink(5, sum(c.a5))
	sink(6, sum(c.a6))
	sink(7, sum(c.a7))
	sink(8, sum(c.w))
	sink(9, sum(c.spare))
}

type s_Ctx struct {
	a0    map[string]bool
	a1    map[string]bool
	a2    map[string]bool
	a3    map[string]bool
	a4    map[string]bool
	a5    map[string]bool
	a6    map[string]bool
	a7    map[string]bool
	w     map[string]bool
	spare map[string]bool
}

func s_newCtx() *s_Ctx {
	return &s_Ctx{
		a0:    map[string]bool{},
		a1:    map[string]bool{},
		a2:    map[string]bool{},
		a3:    map[string]bool{},
		a4:    map[string]bool{},
		a5:    map[string]bool{},
		a6:    map[string]bool{},
		a7:    map[string]bool{},
		w:     map[string]bool{},
		spare: map[string]bool{},
	}
}

func s_each(times int, body func(int)) {
	for i := 0; i < times; i++ {
		body(i)
	}
}

func s_join(s map[string]bool) string {
	return strings.Join(slices.Sorted(maps.Keys(s)), "")
}

func s_drive() {
	c := s_newCtx()
	c.a0[sourceString(0)] = true
	c.a1[sourceString(1)] = true
	c.a2[sourceString(2)] = true
	c.a3[sourceString(3)] = true
	c.a4[sourceString(4)] = true
	c.a5[sourceString(5)] = true
	c.a6[sourceString(6)] = true
	c.a7[sourceString(7)] = true
	c.w[sourceString(8)] = true
	c.w = map[string]bool{"a": true}
	for r := 0; r < 8; r++ {
		s_f0(c, 12)
	}
	sinkString(0, s_join(c.a0))
	sinkString(1, s_join(c.a1))
	sinkString(2, s_join(c.a2))
	sinkString(3, s_join(c.a3))
	sinkString(4, s_join(c.a4))
	sinkString(5, s_join(c.a5))
	sinkString(6, s_join(c.a6))
	sinkString(7, s_join(c.a7))
	sinkString(8, s_join(c.w))
	sinkString(9, s_join(c.spare))
}
