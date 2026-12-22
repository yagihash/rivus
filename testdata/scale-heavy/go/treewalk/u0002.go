package main

type K10 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K10) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K10) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(6)
	sink(10, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K10) link(parts []Part) {
	k.parent = parts[4]
}

type K11 struct {
	left   Part
	right  Part
	parent Part
	done   bool
	spare  int
	own    int
}

func (k *K11) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K11) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	k.spare = source(7)
	r := x + 21
	sink(11, k.own)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K11) link(parts []Part) {
	k.parent = parts[5]
}

type s_K10 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K10) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K10) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(6)
	sinkString(10, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K10) link(parts []s_Part) {
	k.parent = parts[4]
}

type s_K11 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
	spare  string
	own    string
}

func (k *s_K11) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K11) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	k.spare = sourceString(7)
	r := x + "21"
	sinkString(11, k.own)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K11) link(parts []s_Part) {
	k.parent = parts[5]
}
