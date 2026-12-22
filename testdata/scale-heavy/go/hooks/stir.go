package main

func stir0(h *Hub, x int) {
	h.swap(0, 1)
	h.fire(0, x)
	h.swap(0, 1)
	h.all(x)
	h.swap(1, 2)
	h.fire(1, x)
	h.swap(1, 2)
	h.all(x)
}

func s_stir0(h *s_Hub, x string) {
	h.swap(0, 1)
	h.fire(0, x)
	h.swap(0, 1)
	h.all(x)
	h.swap(1, 2)
	h.fire(1, x)
	h.swap(1, 2)
	h.all(x)
}
