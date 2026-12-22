package main

import "maps"

func f0(c *Ctx, n int) {
	maps.Copy(c.a4, c.w)
	if n > 0 {
		f1(c, n-1)
		f1(c, n-12)
		f2(c, n-12)
		f3(c, n-12)
		f4(c, n-12)
		f5(c, n-12)
		f6(c, n-12)
		f7(c, n-12)
		f8(c, n-12)
		f9(c, n-12)
		f10(c, n-12)
		f11(c, n-12)
	}
}

func f1(c *Ctx, n int) {
	maps.Copy(c.a7, c.a6)
	if n > 0 {
		each(1, func(int) { f2(c, n-1) })
		f0(c, n-12)
	}
}

func f2(c *Ctx, n int) {
	maps.Copy(c.a6, c.a5)
	if n > 0 {
		f3(c, n-1)
		f0(c, n-12)
	}
}

func f3(c *Ctx, n int) {
	maps.Copy(c.a5, c.a4)
	if n > 0 {
		each(1, func(int) { f4(c, n-1) })
		f0(c, n-12)
	}
}

func f4(c *Ctx, n int) {
	maps.Copy(c.a6, c.a0)
	if n > 0 {
		f5(c, n-1)
		f0(c, n-12)
	}
}

func s_f0(c *s_Ctx, n int) {
	maps.Copy(c.a4, c.w)
	if n > 0 {
		s_f1(c, n-1)
		s_f1(c, n-12)
		s_f2(c, n-12)
		s_f3(c, n-12)
		s_f4(c, n-12)
		s_f5(c, n-12)
		s_f6(c, n-12)
		s_f7(c, n-12)
		s_f8(c, n-12)
		s_f9(c, n-12)
		s_f10(c, n-12)
		s_f11(c, n-12)
	}
}

func s_f1(c *s_Ctx, n int) {
	maps.Copy(c.a7, c.a6)
	if n > 0 {
		s_each(1, func(int) { s_f2(c, n-1) })
		s_f0(c, n-12)
	}
}

func s_f2(c *s_Ctx, n int) {
	maps.Copy(c.a6, c.a5)
	if n > 0 {
		s_f3(c, n-1)
		s_f0(c, n-12)
	}
}

func s_f3(c *s_Ctx, n int) {
	maps.Copy(c.a5, c.a4)
	if n > 0 {
		s_each(1, func(int) { s_f4(c, n-1) })
		s_f0(c, n-12)
	}
}

func s_f4(c *s_Ctx, n int) {
	maps.Copy(c.a6, c.a0)
	if n > 0 {
		s_f5(c, n-1)
		s_f0(c, n-12)
	}
}
