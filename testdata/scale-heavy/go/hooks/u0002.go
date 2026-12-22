package main

type Obj10 struct {
	next       *Obj10
	val, spare int
}

func hook10(h *Hub, o *Obj10) {
	h.add(func(x int) { o.next.next.next.val = x })
}

type s_Obj10 struct {
	next       *s_Obj10
	val, spare string
}

func s_hook10(h *s_Hub, o *s_Obj10) {
	h.add(func(x string) { o.next.next.next.val = x })
}

type Obj11 struct {
	next       *Obj11
	val, spare int
}

func hook11(h *Hub, o *Obj11) {
	h.add(func(x int) { o.next.next.next.val = x })
}

type s_Obj11 struct {
	next       *s_Obj11
	val, spare string
}

func s_hook11(h *s_Hub, o *s_Obj11) {
	h.add(func(x string) { o.next.next.next.val = x })
}
