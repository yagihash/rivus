package biglib

func Fold0(e *Expr0) *Expr0 {
	if e == nil {
		return nil
	}
	if e.Kind == 1 && e.L != nil && e.R != nil && e.L.Kind == 0 && e.R.Kind == 0 {
		return &Expr0{Val: e.L.Val + e.R.Val}
	}
	return &Expr0{Kind: e.Kind, Val: e.Val, L: Fold0(e.L), R: Fold0(e.R)}
}

func Pass0(x int) int {
	id := func(v int) int { return v }
	return id(x)
}

func SPass0(x string) string {
	id := func(v string) string { return v }
	return id(x)
}

func Store1(x int) int {
	var st []int
	for len(st) < 2 {
		st = append(st, x)
	}
	return st[len(st)-1]
}

func SStore1(x string) string {
	var st []string
	for len(st) < 2 {
		st = append(st, x)
	}
	return st[len(st)-1]
}

func Cb2(x int, f func(int)) {
	id := func(v int) int { return v }
	f(id(x))
}

func SCb2(x string, f func(string)) {
	id := func(v string) string { return v }
	f(id(x))
}

func Drop3(_ int) int {
	return 13
}

func SDrop3(_ string) string {
	return "k3"
}
