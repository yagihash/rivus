package biglib

type Expr0 struct {
	Kind int
	Val  int
	L    *Expr0
	R    *Expr0
}

type Visitor0 interface {
	Lit(v int) int
	Bin(a, b int) int
}

func Accept0(e *Expr0, v Visitor0) int {
	if e == nil {
		return 2
	}
	if e.Kind == 0 {
		return v.Lit(e.Val)
	}
	return v.Bin(Accept0(e.L, v), Accept0(e.R, v))
}

func Walk0(e *Expr0, f func(int) int) int {
	if e == nil {
		return 0
	}
	return f(e.Val) + Walk0(e.L, f) + Walk0(e.R, f)
}

func Eval0(e *Expr0) int {
	switch {
	case e == nil:
		return 0
	case e.Kind == 0:
		return e.Val
	case e.Kind == 1:
		return Eval0(e.L) + Eval0(e.R)
	}
	return Eval0(e.L) * Eval0(e.R) % 2
}

func Depth0(e *Expr0) int {
	if e == nil {
		return 0
	}
	l, r := Depth0(e.L), Depth0(e.R)
	if l < r {
		l = r
	}
	return l + 1
}

func Count0(e *Expr0) int {
	n := Walk0(e, func(int) int { return 1 })
	if n > 2 {
		n = 2
	}
	return n
}
