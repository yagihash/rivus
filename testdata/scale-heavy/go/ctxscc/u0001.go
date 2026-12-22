package main

import "maps"

func f5(c *Ctx, n int) {
	maps.Copy(c.a0, c.a3)
	if n > 0 {
		each(1, func(int) { f6(c, n-1) })
		f0(c, n-12)
	}
}

func f6(c *Ctx, n int) {
	maps.Copy(c.a3, c.a2)
	if n > 0 {
		f7(c, n-1)
		f0(c, n-12)
	}
}

func f7(c *Ctx, n int) {
	maps.Copy(c.a2, c.a1)
	if n > 0 {
		each(1, func(int) { f8(c, n-1) })
		f0(c, n-12)
	}
}

func f8(c *Ctx, n int) {
	maps.Copy(c.a1, c.a0)
	if n > 0 {
		f9(c, n-1)
		f0(c, n-12)
	}
}

func f9(c *Ctx, n int) {
	maps.Copy(c.a4, c.w)
	if n > 0 {
		each(1, func(int) { f10(c, n-1) })
		f0(c, n-12)
	}
}

func s_f5(c *s_Ctx, n int) {
	maps.Copy(c.a0, c.a3)
	if n > 0 {
		s_each(1, func(int) { s_f6(c, n-1) })
		s_f0(c, n-12)
	}
}

func s_f6(c *s_Ctx, n int) {
	maps.Copy(c.a3, c.a2)
	if n > 0 {
		s_f7(c, n-1)
		s_f0(c, n-12)
	}
}

func s_f7(c *s_Ctx, n int) {
	maps.Copy(c.a2, c.a1)
	if n > 0 {
		s_each(1, func(int) { s_f8(c, n-1) })
		s_f0(c, n-12)
	}
}

func s_f8(c *s_Ctx, n int) {
	maps.Copy(c.a1, c.a0)
	if n > 0 {
		s_f9(c, n-1)
		s_f0(c, n-12)
	}
}

func s_f9(c *s_Ctx, n int) {
	maps.Copy(c.a4, c.w)
	if n > 0 {
		s_each(1, func(int) { s_f10(c, n-1) })
		s_f0(c, n-12)
	}
}
