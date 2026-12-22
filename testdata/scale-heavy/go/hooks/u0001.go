package main

type Obj5 struct {
	next       *Obj5
	val, spare int
}

func hook5(h *Hub, o *Obj5) {
	h.add(func(x int) { o.next.next.next.val = x })
}

type s_Obj5 struct {
	next       *s_Obj5
	val, spare string
}

func s_hook5(h *s_Hub, o *s_Obj5) {
	h.add(func(x string) { o.next.next.next.val = x })
}

type Obj6 struct {
	next       *Obj6
	val, spare int
}

func hook6(h *Hub, o *Obj6) {
	h.add(func(x int) { o.next.next.next.val = x })
}

type s_Obj6 struct {
	next       *s_Obj6
	val, spare string
}

func s_hook6(h *s_Hub, o *s_Obj6) {
	h.add(func(x string) { o.next.next.next.val = x })
}

type Obj7 struct {
	next       *Obj7
	val, spare int
}

func hook7(h *Hub, o *Obj7) {
	h.add(func(x int) { o.next.next.next.val = x })
}

type s_Obj7 struct {
	next       *s_Obj7
	val, spare string
}

func s_hook7(h *s_Hub, o *s_Obj7) {
	h.add(func(x string) { o.next.next.next.val = x })
}

type Obj8 struct {
	next       *Obj8
	val, spare int
}

func hook8(h *Hub, o *Obj8) {
	h.add(func(x int) { o.next.next.next.val = x })
}

type s_Obj8 struct {
	next       *s_Obj8
	val, spare string
}

func s_hook8(h *s_Hub, o *s_Obj8) {
	h.add(func(x string) { o.next.next.next.val = x })
}

type Obj9 struct {
	next       *Obj9
	val, spare int
}

func hook9(h *Hub, o *Obj9) {
	h.add(func(x int) { o.next.next.next.val = x })
}

type s_Obj9 struct {
	next       *s_Obj9
	val, spare string
}

func s_hook9(h *s_Hub, o *s_Obj9) {
	h.add(func(x string) { o.next.next.next.val = x })
}
