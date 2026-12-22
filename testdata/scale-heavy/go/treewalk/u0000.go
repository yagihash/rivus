package main

type Part interface {
	Each(f func(Part))
	Walk(x int) int
}

type K0 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K0) Each(f func(Part)) {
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

func (k *K0) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(0)
	sink(0, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K0) link(parts []Part) {
	k.left = parts[1]
	k.right = parts[2]
}

type K1 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K1) Each(f func(Part)) {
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

func (k *K1) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 11
	sink(1, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K1) link(parts []Part) {
	k.left = parts[3]
	k.right = parts[4]
	k.parent = parts[0]
}

type K2 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K2) Each(f func(Part)) {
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

func (k *K2) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(1)
	sink(2, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K2) link(parts []Part) {
	k.left = parts[5]
	k.right = parts[6]
	k.parent = parts[0]
}

type K3 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K3) Each(f func(Part)) {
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

func (k *K3) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 13
	sink(3, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K3) link(parts []Part) {
	k.left = parts[7]
	k.right = parts[8]
	k.parent = parts[1]
}

type K4 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K4) Each(f func(Part)) {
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

func (k *K4) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(2)
	sink(4, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K4) link(parts []Part) {
	k.left = parts[9]
	k.right = parts[10]
	k.parent = parts[1]
}

type s_Part interface {
	Each(f func(s_Part))
	Walk(x string) string
}

type s_K0 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K0) Each(f func(s_Part)) {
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

func (k *s_K0) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(0)
	sinkString(0, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K0) link(parts []s_Part) {
	k.left = parts[1]
	k.right = parts[2]
}

type s_K1 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K1) Each(f func(s_Part)) {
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

func (k *s_K1) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "11"
	sinkString(1, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K1) link(parts []s_Part) {
	k.left = parts[3]
	k.right = parts[4]
	k.parent = parts[0]
}

type s_K2 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K2) Each(f func(s_Part)) {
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

func (k *s_K2) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(1)
	sinkString(2, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K2) link(parts []s_Part) {
	k.left = parts[5]
	k.right = parts[6]
	k.parent = parts[0]
}

type s_K3 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K3) Each(f func(s_Part)) {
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

func (k *s_K3) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "13"
	sinkString(3, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K3) link(parts []s_Part) {
	k.left = parts[7]
	k.right = parts[8]
	k.parent = parts[1]
}

type s_K4 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K4) Each(f func(s_Part)) {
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

func (k *s_K4) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(2)
	sinkString(4, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K4) link(parts []s_Part) {
	k.left = parts[9]
	k.right = parts[10]
	k.parent = parts[1]
}
