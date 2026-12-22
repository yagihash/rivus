package main

type Hub struct{ fs []func(int) }

func (h *Hub) add(f func(int)) {
	h.fs = append(h.fs, f)
}

func (h *Hub) fire(i int, x int) {
	h.fs[i](x)
}

func (h *Hub) swap(a, b int) {
	h.fs[a], h.fs[b] = h.fs[b], h.fs[a]
}

func (h *Hub) all(x int) {
	for _, f := range h.fs {
		f(x)
	}
}

func drive() {
	h := &Hub{}
	vals, objs := make([]int, 12), make([]any, 12)
	load0(vals)
	build0(h, objs)
	x := source(13)
	stir0(h, x)
	for m := 0; 3*m+1 < 12; m += 2 {
		h.swap(3*m, 3*m+1)
	}
	for i := 2; i < 12; i += 3 {
		h.fire(i, vals[i])
	}
	h.all(source(12))
	for i := 0; i < 12; i++ {
		if i%3 != 2 {
			h.fire(i, vals[i])
		}
	}
	check0(objs)
}

type s_Hub struct{ fs []func(string) }

func (h *s_Hub) add(f func(string)) {
	h.fs = append(h.fs, f)
}

func (h *s_Hub) fire(i int, x string) {
	h.fs[i](x)
}

func (h *s_Hub) swap(a, b int) {
	h.fs[a], h.fs[b] = h.fs[b], h.fs[a]
}

func (h *s_Hub) all(x string) {
	for _, f := range h.fs {
		f(x)
	}
}

func s_drive() {
	h := &s_Hub{}
	vals, objs := make([]string, 12), make([]any, 12)
	s_load0(vals)
	s_build0(h, objs)
	x := sourceString(13)
	s_stir0(h, x)
	for m := 0; 3*m+1 < 12; m += 2 {
		h.swap(3*m, 3*m+1)
	}
	for i := 2; i < 12; i += 3 {
		h.fire(i, vals[i])
	}
	h.all(sourceString(12))
	for i := 0; i < 12; i++ {
		if i%3 != 2 {
			h.fire(i, vals[i])
		}
	}
	s_check0(objs)
}
