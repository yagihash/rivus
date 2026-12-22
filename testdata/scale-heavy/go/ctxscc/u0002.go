package main

import "maps"

func f10(c *Ctx, n int) {
	maps.Copy(c.a7, c.a6)
	if n > 0 {
		f11(c, n-1)
		f0(c, n-12)
	}
}

func f11(c *Ctx, n int) {
	maps.Copy(c.a6, c.a5)
	if n > 0 {
		each(1, func(int) { f0(c, n-1) })
		f0(c, n-12)
	}
}

func s_f10(c *s_Ctx, n int) {
	maps.Copy(c.a7, c.a6)
	if n > 0 {
		s_f11(c, n-1)
		s_f0(c, n-12)
	}
}

func s_f11(c *s_Ctx, n int) {
	maps.Copy(c.a6, c.a5)
	if n > 0 {
		s_each(1, func(int) { s_f0(c, n-1) })
		s_f0(c, n-12)
	}
}
