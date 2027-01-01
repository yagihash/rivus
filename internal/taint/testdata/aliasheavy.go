package main

import (
	"fmt"
	"strconv"
	"strings"
)

var _ = strconv.Itoa

func src(s string) string { return s }

func sink(n int, s string) {
	for _, p := range strings.Split(s, "SRC")[1:] {
		fmt.Println("HIT", n, strings.SplitN(p, ";", 2)[0])
	}
}

var rec int

type T1 struct {
	A, B string
	N    int
	P    *T2
	V    T2
	S    []*T2
	W    []T2
	M    map[string]*T2
	I    any
	H    []string
}

func new1() *T1 {
	x := &T1{}
	init1(x)
	return x
}

func init1(x *T1) {
	x.P = new2()
	init2(&x.V)
	x.S = []*T2{new2()}
	x.W = make([]T2, 1)
	init2(&x.W[0])
	x.M = map[string]*T2{"k": new2()}
	x.I = new2()
	x.H = []string{"", ""}
}

type T2 struct {
	A, B string
	N    int
	P    *T3
	V    T3
	S    []*T3
	W    []T3
	M    map[string]*T3
	I    any
	H    []string
}

func new2() *T2 {
	x := &T2{}
	init2(x)
	return x
}

func init2(x *T2) {
	x.P = new3()
	init3(&x.V)
	x.S = []*T3{new3()}
	x.W = make([]T3, 1)
	init3(&x.W[0])
	x.M = map[string]*T3{"k": new3()}
	x.I = new3()
	x.H = []string{"", ""}
}

type T3 struct {
	A, B string
	N    int
	P    *T4
	V    T4
	S    []*T4
	W    []T4
	M    map[string]*T4
	I    any
	H    []string
}

func new3() *T3 {
	x := &T3{}
	init3(x)
	return x
}

func init3(x *T3) {
	x.P = new4()
	init4(&x.V)
	x.S = []*T4{new4()}
	x.W = make([]T4, 1)
	init4(&x.W[0])
	x.M = map[string]*T4{"k": new4()}
	x.I = new4()
	x.H = []string{"", ""}
}

type T4 struct {
	A, B string
	N    int
	P    *T5
	V    T5
	S    []*T5
	W    []T5
	M    map[string]*T5
	I    any
	H    []string
}

func new4() *T4 {
	x := &T4{}
	init4(x)
	return x
}

func init4(x *T4) {
	x.P = new5()
	init5(&x.V)
	x.S = []*T5{new5()}
	x.W = make([]T5, 1)
	init5(&x.W[0])
	x.M = map[string]*T5{"k": new5()}
	x.I = new5()
	x.H = []string{"", ""}
}

type T5 struct {
	A, B string
	N    int
	P    *T6
	V    T6
	S    []*T6
	W    []T6
	M    map[string]*T6
	I    any
	H    []string
}

func new5() *T5 {
	x := &T5{}
	init5(x)
	return x
}

func init5(x *T5) {
	x.P = new6()
	init6(&x.V)
	x.S = []*T6{new6()}
	x.W = make([]T6, 1)
	init6(&x.W[0])
	x.M = map[string]*T6{"k": new6()}
	x.I = new6()
	x.H = []string{"", ""}
}

type T6 struct {
	A, B string
	N    int
	H    []string
}

func new6() *T6 { return &T6{H: []string{"", ""}} }

func init6(x *T6) { x.H = []string{"", ""} }

func f0(a0 *T1, a1 *T2) {
	for _, r2497773 := range a1.V.M {
		sink(1, r2497773.B)
		a0.W[0].V.W[0].W[0].V.A = r2497773.A
	}
}

func f1(a0 *T4) *T6 {
	a0.A = src("SRC1;")
	a0.W[0].V.A = src("SRC2;")
	a0.W[0].W[0].N += a0.W[0].W[0].N
	return &a0.W[0].W[0]
}

func f2(a0 string, a1 *T3, a2 *T4) {
	sink(2, a2.W[0].V.B)
}

func main() {
	v0 := new1()
	v1 := new1()
	v2 := new1()
	v2.W[0].V.W[0].W[0].A = src("SRC3;")
	v0.W[0].V.W[0].W[0].V.A = src("SRC4;")
	v0.W[0].V.W[0].W[0].V.A = src("SRC5;")
	v0.A = src("SRC6;")
	v1.A = src("SRC7;")
	g5764080 := f1(&v1.W[0].V.W[0])
	_ = g5764080
	sink(3, v0.W[0].V.W[0].W[0].W[0].A)
	v2.W[0].H = []string{g5764080.H[0], v1.A}
	s9214441 := v1.A
	_ = s9214441
	*g5764080 = *g5764080
	{
		i := v0.W[0].V.W[0].W[0].N + 1
		g5764080.A = v1.H[i%1] + g5764080.B
	}
	v0.W[0].V.W[0].B = src("SRC8;")
	g5764080.N = v1.W[0].N + len(v1.A)
	n4_3_8_340132 := &v2.W[0].V.W[0]
	_ = n4_3_8_340132
	cn5_3_8_974726 := *&v2.W[0].V.W[0].W[0]
	n5_3_8_974726 := &cn5_3_8_974726
	_ = n5_3_8_974726
	n4_3_8_340132.W[0].W[0].H[v2.W[0].V.W[0].N%1] = g5764080.A
	c819635 := func() string { return v0.B }
	g5764080.A = c819635()
	v1.H[0] = src("SRC9;")
	sink(4, v0.W[0].H[0])
	sink(5, n5_3_8_974726.V.B)
	sink(6, v0.B)
	sink(7, v0.W[0].V.W[0].A)
	sink(8, v0.W[0].V.W[0].W[0].B)
}
