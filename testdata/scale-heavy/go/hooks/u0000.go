package main

type Obj0 struct {
	next       *Obj0
	val, spare int
}

func hook0(h *Hub, o *Obj0) {
	h.add(func(x int) { o.next.next.next.val = x })
}

type s_Obj0 struct {
	next       *s_Obj0
	val, spare string
}

func s_hook0(h *s_Hub, o *s_Obj0) {
	h.add(func(x string) { o.next.next.next.val = x })
}

type Obj1 struct {
	next       *Obj1
	val, spare int
}

func hook1(h *Hub, o *Obj1) {
	h.add(func(x int) { o.next.next.next.val = x })
}

type s_Obj1 struct {
	next       *s_Obj1
	val, spare string
}

func s_hook1(h *s_Hub, o *s_Obj1) {
	h.add(func(x string) { o.next.next.next.val = x })
}

type Obj2 struct {
	next       *Obj2
	val, spare int
}

func hook2(h *Hub, o *Obj2) {
	h.add(func(x int) { o.next.next.next.val = x })
}

type s_Obj2 struct {
	next       *s_Obj2
	val, spare string
}

func s_hook2(h *s_Hub, o *s_Obj2) {
	h.add(func(x string) { o.next.next.next.val = x })
}

type Obj3 struct {
	next       *Obj3
	val, spare int
}

func hook3(h *Hub, o *Obj3) {
	h.add(func(x int) { o.next.next.next.val = x })
}

type s_Obj3 struct {
	next       *s_Obj3
	val, spare string
}

func s_hook3(h *s_Hub, o *s_Obj3) {
	h.add(func(x string) { o.next.next.next.val = x })
}

type Obj4 struct {
	next       *Obj4
	val, spare int
}

func hook4(h *Hub, o *Obj4) {
	h.add(func(x int) { o.next.next.next.val = x })
}

type s_Obj4 struct {
	next       *s_Obj4
	val, spare string
}

func s_hook4(h *s_Hub, o *s_Obj4) {
	h.add(func(x string) { o.next.next.next.val = x })
}
