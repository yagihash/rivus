package main

var calls int

type handler func(*W0)

func wrap0(next handler) handler {
	return func(r *W0) {
		calls++
		next(r)
	}
}

func wrap1(next handler) handler {
	return func(r *W0) {
		calls++
		next(r)
	}
}

func wrap2(next handler) handler {
	return func(r *W0) {
		calls++
		next(r)
	}
}

func wrap3(next handler) handler {
	return func(r *W0) {
		calls++
		next(r)
	}
}

func drop(next handler) handler {
	return func(*W0) { next(new_wide()) }
}

func build0(h handler) handler {
	return wrap0(build1(h))
}

func build1(h handler) handler {
	return wrap1(build2(h))
}

func build2(h handler) handler {
	return wrap2(build3(h))
}

func build3(h handler) handler {
	return wrap3(h)
}

func cbuild0(h handler) handler {
	return wrap0(cbuild1(h))
}

func cbuild1(h handler) handler {
	return wrap1(cbuild2(h))
}

func cbuild2(h handler) handler {
	return drop(cbuild3(h))
}

func cbuild3(h handler) handler {
	return wrap3(h)
}

type s_handler func(*s_W0)

func s_wrap0(next s_handler) s_handler {
	return func(r *s_W0) {
		calls++
		next(r)
	}
}

func s_wrap1(next s_handler) s_handler {
	return func(r *s_W0) {
		calls++
		next(r)
	}
}

func s_wrap2(next s_handler) s_handler {
	return func(r *s_W0) {
		calls++
		next(r)
	}
}

func s_wrap3(next s_handler) s_handler {
	return func(r *s_W0) {
		calls++
		next(r)
	}
}

func s_drop(next s_handler) s_handler {
	return func(*s_W0) { next(s_new_wide()) }
}

func s_build0(h s_handler) s_handler {
	return s_wrap0(s_build1(h))
}

func s_build1(h s_handler) s_handler {
	return s_wrap1(s_build2(h))
}

func s_build2(h s_handler) s_handler {
	return s_wrap2(s_build3(h))
}

func s_build3(h s_handler) s_handler {
	return s_wrap3(h)
}

func s_cbuild0(h s_handler) s_handler {
	return s_wrap0(s_cbuild1(h))
}

func s_cbuild1(h s_handler) s_handler {
	return s_wrap1(s_cbuild2(h))
}

func s_cbuild2(h s_handler) s_handler {
	return s_drop(s_cbuild3(h))
}

func s_cbuild3(h s_handler) s_handler {
	return s_wrap3(h)
}
