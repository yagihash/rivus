package main

type W0 struct {
	a0   int
	a1   int
	a2   int
	a3   int
	a4   int
	a5   int
	a6   int
	a7   int
	next *W1
}

type W1 struct {
	a0   int
	a1   int
	a2   int
	a3   int
	a4   int
	a5   int
	a6   int
	a7   int
	next *W2
}

type W2 struct {
	a0 int
	a1 int
	a2 int
	a3 int
	a4 int
	a5 int
	a6 int
	a7 int
}

func new_wide() *W0 {
	return &W0{next: &W1{next: &W2{}}}
}

func set_0(w *W0, v int) *W0 {
	w.a0 = v
	return w
}

func get_0(w *W0) int { return w.a0 }

func set_1(w *W0, v int) *W0 {
	w.a1 = v
	return w
}

func get_1(w *W0) int { return w.a1 }

func set_2(w *W0, v int) *W0 {
	w.a2 = v
	return w
}

func get_2(w *W0) int { return w.a2 }

func set_3(w *W0, v int) *W0 {
	w.a3 = v
	return w
}

func get_3(w *W0) int { return w.a3 }

func set_4(w *W0, v int) *W0 {
	w.a4 = v
	return w
}

func get_4(w *W0) int { return w.a4 }

func set_5(w *W0, v int) *W0 {
	w.a5 = v
	return w
}

func get_5(w *W0) int { return w.a5 }

func set_6(w *W0, v int) *W0 {
	w.a6 = v
	return w
}

func get_6(w *W0) int { return w.a6 }

func set_7(w *W0, v int) *W0 {
	w.a7 = v
	return w
}

func get_7(w *W0) int { return w.a7 }

func set_8(w *W0, v int) *W0 {
	w.next.a0 = v
	return w
}

func get_8(w *W0) int { return w.next.a0 }

func set_9(w *W0, v int) *W0 {
	w.next.a1 = v
	return w
}

func get_9(w *W0) int { return w.next.a1 }

func set_10(w *W0, v int) *W0 {
	w.next.a2 = v
	return w
}

func get_10(w *W0) int { return w.next.a2 }

func set_11(w *W0, v int) *W0 {
	w.next.a3 = v
	return w
}

func get_11(w *W0) int { return w.next.a3 }

func set_12(w *W0, v int) *W0 {
	w.next.a4 = v
	return w
}

func get_12(w *W0) int { return w.next.a4 }

func set_13(w *W0, v int) *W0 {
	w.next.a5 = v
	return w
}

func get_13(w *W0) int { return w.next.a5 }

func set_14(w *W0, v int) *W0 {
	w.next.a6 = v
	return w
}

func get_14(w *W0) int { return w.next.a6 }

func set_15(w *W0, v int) *W0 {
	w.next.a7 = v
	return w
}

func get_15(w *W0) int { return w.next.a7 }

func set_16(w *W0, v int) *W0 {
	w.next.next.a0 = v
	return w
}

func get_16(w *W0) int { return w.next.next.a0 }

func set_17(w *W0, v int) *W0 {
	w.next.next.a1 = v
	return w
}

func get_17(w *W0) int { return w.next.next.a1 }

func set_18(w *W0, v int) *W0 {
	w.next.next.a2 = v
	return w
}

func get_18(w *W0) int { return w.next.next.a2 }

func set_19(w *W0, v int) *W0 {
	w.next.next.a3 = v
	return w
}

func get_19(w *W0) int { return w.next.next.a3 }

func set_20(w *W0, v int) *W0 {
	w.next.next.a4 = v
	return w
}

func get_20(w *W0) int { return w.next.next.a4 }

func set_21(w *W0, v int) *W0 {
	w.next.next.a5 = v
	return w
}

func get_21(w *W0) int { return w.next.next.a5 }

func set_22(w *W0, v int) *W0 {
	w.next.next.a6 = v
	return w
}

func get_22(w *W0) int { return w.next.next.a6 }

func set_23(w *W0, v int) *W0 {
	w.next.next.a7 = v
	return w
}

func get_23(w *W0) int { return w.next.next.a7 }

func rebuild0(w *W0) *W0 {
	w1 := w.next
	w2 := w1.next
	n2 := &W2{}
	n2.a0 = w2.a0
	n2.a1 = w2.a1
	n2.a2 = w2.a2
	n2.a3 = w2.a3
	n2.a4 = w2.a4
	n2.a5 = w2.a5
	n2.a6 = w2.a6
	n2.a7 = w2.a7
	n1 := &W1{next: n2}
	n1.a0 = w1.a0
	n1.a1 = w1.a1
	n1.a2 = w1.a2
	n1.a3 = w1.a3
	n1.a4 = w1.a4
	n1.a5 = w1.a5
	n1.a6 = w1.a6
	n1.a7 = w1.a7
	n0 := &W0{next: n1}
	n0.a0 = w.a0
	n0.a1 = w.a1
	n0.a2 = w.a2
	n0.a3 = w.a3
	n0.a4 = w.a4
	n0.a5 = w.a5
	n0.a6 = w.a6
	n0.a7 = w.a7
	return rebuild1(n0)
}

func rebuild1(w *W0) *W0 {
	w1 := w.next
	w2 := w1.next
	n2 := &W2{}
	n2.a0 = w2.a0
	n2.a1 = w2.a1
	n2.a2 = w2.a2
	n2.a3 = w2.a3
	n2.a4 = w2.a4
	n2.a5 = w2.a5
	n2.a6 = w2.a6
	n2.a7 = w2.a7
	n1 := &W1{next: n2}
	n1.a0 = w1.a0
	n1.a1 = w1.a1
	n1.a2 = w1.a2
	n1.a3 = w1.a3
	n1.a4 = w1.a4
	n1.a5 = w1.a5
	n1.a6 = w1.a6
	n1.a7 = w1.a7
	n0 := &W0{next: n1}
	n0.a0 = w.a0
	n0.a1 = w.a1
	n0.a2 = w.a2
	n0.a3 = w.a3
	n0.a4 = w.a4
	n0.a5 = w.a5
	n0.a6 = w.a6
	n0.a7 = w.a7
	return n0
}

func hop0(w *W0) *W0 { return hop1(w) }

func hop1(w *W0) *W0 { return hop2(w) }

func hop2(w *W0) *W0 { return hop3(w) }

func hop3(w *W0) *W0 { return w }

type s_W0 struct {
	a0   string
	a1   string
	a2   string
	a3   string
	a4   string
	a5   string
	a6   string
	a7   string
	next *s_W1
}

type s_W1 struct {
	a0   string
	a1   string
	a2   string
	a3   string
	a4   string
	a5   string
	a6   string
	a7   string
	next *s_W2
}

type s_W2 struct {
	a0 string
	a1 string
	a2 string
	a3 string
	a4 string
	a5 string
	a6 string
	a7 string
}

func s_new_wide() *s_W0 {
	return &s_W0{next: &s_W1{next: &s_W2{}}}
}

func s_set_0(w *s_W0, v string) *s_W0 {
	w.a0 = v
	return w
}

func s_get_0(w *s_W0) string { return w.a0 }

func s_set_1(w *s_W0, v string) *s_W0 {
	w.a1 = v
	return w
}

func s_get_1(w *s_W0) string { return w.a1 }

func s_set_2(w *s_W0, v string) *s_W0 {
	w.a2 = v
	return w
}

func s_get_2(w *s_W0) string { return w.a2 }

func s_set_3(w *s_W0, v string) *s_W0 {
	w.a3 = v
	return w
}

func s_get_3(w *s_W0) string { return w.a3 }

func s_set_4(w *s_W0, v string) *s_W0 {
	w.a4 = v
	return w
}

func s_get_4(w *s_W0) string { return w.a4 }

func s_set_5(w *s_W0, v string) *s_W0 {
	w.a5 = v
	return w
}

func s_get_5(w *s_W0) string { return w.a5 }

func s_set_6(w *s_W0, v string) *s_W0 {
	w.a6 = v
	return w
}

func s_get_6(w *s_W0) string { return w.a6 }

func s_set_7(w *s_W0, v string) *s_W0 {
	w.a7 = v
	return w
}

func s_get_7(w *s_W0) string { return w.a7 }

func s_set_8(w *s_W0, v string) *s_W0 {
	w.next.a0 = v
	return w
}

func s_get_8(w *s_W0) string { return w.next.a0 }

func s_set_9(w *s_W0, v string) *s_W0 {
	w.next.a1 = v
	return w
}

func s_get_9(w *s_W0) string { return w.next.a1 }

func s_set_10(w *s_W0, v string) *s_W0 {
	w.next.a2 = v
	return w
}

func s_get_10(w *s_W0) string { return w.next.a2 }

func s_set_11(w *s_W0, v string) *s_W0 {
	w.next.a3 = v
	return w
}

func s_get_11(w *s_W0) string { return w.next.a3 }

func s_set_12(w *s_W0, v string) *s_W0 {
	w.next.a4 = v
	return w
}

func s_get_12(w *s_W0) string { return w.next.a4 }

func s_set_13(w *s_W0, v string) *s_W0 {
	w.next.a5 = v
	return w
}

func s_get_13(w *s_W0) string { return w.next.a5 }

func s_set_14(w *s_W0, v string) *s_W0 {
	w.next.a6 = v
	return w
}

func s_get_14(w *s_W0) string { return w.next.a6 }

func s_set_15(w *s_W0, v string) *s_W0 {
	w.next.a7 = v
	return w
}

func s_get_15(w *s_W0) string { return w.next.a7 }

func s_set_16(w *s_W0, v string) *s_W0 {
	w.next.next.a0 = v
	return w
}

func s_get_16(w *s_W0) string { return w.next.next.a0 }

func s_set_17(w *s_W0, v string) *s_W0 {
	w.next.next.a1 = v
	return w
}

func s_get_17(w *s_W0) string { return w.next.next.a1 }

func s_set_18(w *s_W0, v string) *s_W0 {
	w.next.next.a2 = v
	return w
}

func s_get_18(w *s_W0) string { return w.next.next.a2 }

func s_set_19(w *s_W0, v string) *s_W0 {
	w.next.next.a3 = v
	return w
}

func s_get_19(w *s_W0) string { return w.next.next.a3 }

func s_set_20(w *s_W0, v string) *s_W0 {
	w.next.next.a4 = v
	return w
}

func s_get_20(w *s_W0) string { return w.next.next.a4 }

func s_set_21(w *s_W0, v string) *s_W0 {
	w.next.next.a5 = v
	return w
}

func s_get_21(w *s_W0) string { return w.next.next.a5 }

func s_set_22(w *s_W0, v string) *s_W0 {
	w.next.next.a6 = v
	return w
}

func s_get_22(w *s_W0) string { return w.next.next.a6 }

func s_set_23(w *s_W0, v string) *s_W0 {
	w.next.next.a7 = v
	return w
}

func s_get_23(w *s_W0) string { return w.next.next.a7 }

func s_rebuild0(w *s_W0) *s_W0 {
	w1 := w.next
	w2 := w1.next
	n2 := &s_W2{}
	n2.a0 = w2.a0
	n2.a1 = w2.a1
	n2.a2 = w2.a2
	n2.a3 = w2.a3
	n2.a4 = w2.a4
	n2.a5 = w2.a5
	n2.a6 = w2.a6
	n2.a7 = w2.a7
	n1 := &s_W1{next: n2}
	n1.a0 = w1.a0
	n1.a1 = w1.a1
	n1.a2 = w1.a2
	n1.a3 = w1.a3
	n1.a4 = w1.a4
	n1.a5 = w1.a5
	n1.a6 = w1.a6
	n1.a7 = w1.a7
	n0 := &s_W0{next: n1}
	n0.a0 = w.a0
	n0.a1 = w.a1
	n0.a2 = w.a2
	n0.a3 = w.a3
	n0.a4 = w.a4
	n0.a5 = w.a5
	n0.a6 = w.a6
	n0.a7 = w.a7
	return s_rebuild1(n0)
}

func s_rebuild1(w *s_W0) *s_W0 {
	w1 := w.next
	w2 := w1.next
	n2 := &s_W2{}
	n2.a0 = w2.a0
	n2.a1 = w2.a1
	n2.a2 = w2.a2
	n2.a3 = w2.a3
	n2.a4 = w2.a4
	n2.a5 = w2.a5
	n2.a6 = w2.a6
	n2.a7 = w2.a7
	n1 := &s_W1{next: n2}
	n1.a0 = w1.a0
	n1.a1 = w1.a1
	n1.a2 = w1.a2
	n1.a3 = w1.a3
	n1.a4 = w1.a4
	n1.a5 = w1.a5
	n1.a6 = w1.a6
	n1.a7 = w1.a7
	n0 := &s_W0{next: n1}
	n0.a0 = w.a0
	n0.a1 = w.a1
	n0.a2 = w.a2
	n0.a3 = w.a3
	n0.a4 = w.a4
	n0.a5 = w.a5
	n0.a6 = w.a6
	n0.a7 = w.a7
	return n0
}

func s_hop0(w *s_W0) *s_W0 { return s_hop1(w) }

func s_hop1(w *s_W0) *s_W0 { return s_hop2(w) }

func s_hop2(w *s_W0) *s_W0 { return s_hop3(w) }

func s_hop3(w *s_W0) *s_W0 { return w }
