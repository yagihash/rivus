package main

type K5 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K5) Each(f func(Part)) {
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

func (k *K5) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 15
	sink(5, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K5) link(parts []Part) {
	k.left = parts[11]
	k.parent = parts[2]
}

type K6 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K6) Each(f func(Part)) {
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

func (k *K6) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(3)
	sink(6, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K6) link(parts []Part) {
	k.parent = parts[2]
}

type K7 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K7) Each(f func(Part)) {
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

func (k *K7) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 17
	sink(7, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K7) link(parts []Part) {
	k.parent = parts[3]
}

type K8 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K8) Each(f func(Part)) {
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

func (k *K8) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(4)
	sink(8, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K8) link(parts []Part) {
	k.parent = parts[3]
}

type K9 struct {
	left   Part
	right  Part
	parent Part
	done   bool
	spare  int
	own    int
}

func (k *K9) Each(f func(Part)) {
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

func (k *K9) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	k.spare = source(5)
	r := x + 19
	sink(9, k.own)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K9) link(parts []Part) {
	k.parent = parts[4]
}

type s_K5 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K5) Each(f func(s_Part)) {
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

func (k *s_K5) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "15"
	sinkString(5, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K5) link(parts []s_Part) {
	k.left = parts[11]
	k.parent = parts[2]
}

type s_K6 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K6) Each(f func(s_Part)) {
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

func (k *s_K6) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(3)
	sinkString(6, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K6) link(parts []s_Part) {
	k.parent = parts[2]
}

type s_K7 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K7) Each(f func(s_Part)) {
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

func (k *s_K7) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "17"
	sinkString(7, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K7) link(parts []s_Part) {
	k.parent = parts[3]
}

type s_K8 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K8) Each(f func(s_Part)) {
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

func (k *s_K8) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(4)
	sinkString(8, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K8) link(parts []s_Part) {
	k.parent = parts[3]
}

type s_K9 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
	spare  string
	own    string
}

func (k *s_K9) Each(f func(s_Part)) {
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

func (k *s_K9) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	k.spare = sourceString(5)
	r := x + "19"
	sinkString(9, k.own)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K9) link(parts []s_Part) {
	k.parent = parts[4]
}
