// The shapes where the functions a value may be are made of themselves: a wrapper of the value that was selected before,
// through a loop or a recursion. A set that is taken while it is still being made lacks some of its functions, and a call
// that is narrowed to it loses the flows through those.
package funcorigin

import "example.com/cases/lib"

type pair func(a, b string)

func loopSelectFirst(a, b string) { lib.Sink(b) }
func loopSelectOther(a, b string) { lib.Sink(b) } // @sink(loopSelect)

func swapLoopSelect(next pair) pair { return func(a, b string) { next(b, a) } }

func LoopSelect(n int) {
	var x pair = loopSelectFirst
	for i := 0; i < n; i++ {
		var y pair
		if i%2 == 1 {
			y = swapLoopSelect(x)
		} else {
			y = loopSelectOther
		}
		y(lib.Source(), "clean") // @source(loopSelect)
		x = y
	}
}

func recFirst(a, b string) { lib.Sink(b) } // @sink(recFirst)
func recOther(a, b string) {}

func swapRec(next pair) pair { return func(a, b string) { next(b, a) } }

// A recursive function wraps what it gets from itself.
func nest(n int) pair {
	if n <= 0 {
		return recFirst
	}
	var x pair = recOther
	if n%3 != 0 {
		x = nest(n - 1)
	}
	return swapRec(x)
}

func Recursive(n int) {
	nest(n)(lib.Source(), "clean") // @source(recFirst)
}

func capFirst(a, b string)   { lib.Sink(a) } // @sink(captured)
func capOther(a, b string)   { lib.Sink(a) }
func capNothing(a, b string) {}

// A closure captures a variable of a loop whose value may be the closure of the round before. The other value that the
// variable may be keeps what is read of it on the way from being empty.
func Captured(n int) {
	var x pair = capFirst
	for i := 0; i < n; i++ {
		p := x
		if i == 7 {
			p = capNothing
		}
		var y pair = func(a, b string) { p(b, a) }
		if i%2 == 1 {
			y = capOther
		}
		x = y
	}
	x("clean", lib.Source()) // @source(captured)
}

func exFirst(a, b string)  { lib.Sink(b) } // @sink(exFirst)
func exSecond(a, b string) {}

func swapEx(next pair) pair { return func(a, b string) { next(b, a) } }

// Two variables change places.
func Exchange(n int) {
	var x, y pair = exFirst, exSecond
	for i := 0; i < n; i++ {
		x, y = swapEx(y), x
	}
	x(lib.Source(), "clean") // @source(exFirst)
}

func mutFirst(a, b string) { lib.Sink(b) } // @sink(mutFirst)
func mutOther(a, b string) {}

func swapMut(next pair) pair { return func(a, b string) { next(b, a) } }
func keepMut(next pair) pair { return func(a, b string) { next(a, b) } }

// Two functions that make wrappers call each other.
func mutA(n int) pair {
	if n <= 0 {
		return mutFirst
	}
	var x pair = mutOther
	if n%3 != 0 {
		x = mutB(n - 1)
	}
	return swapMut(x)
}

func mutNothing(a, b string) {}

func mutB(n int) pair {
	x := mutA(n - 1)
	if n == 7 {
		x = mutNothing
	}
	return keepMut(x)
}

func Mutual(n int) {
	mutA(n)(lib.Source(), "clean") // @source(mutFirst)
}

func resOther(a, b string) {}
func resFirst(a, b string) { lib.Sink(a) } // @sink(results)

// A recursive function returns the results of its own call in another order, so one of its results is asked for while
// another is on the way.
func swapResults(n int) (pair, pair) {
	if n <= 0 {
		return resOther, resFirst
	}
	x, y := swapResults(n - 1)
	return y, x
}

func Results(n int) {
	h, _ := swapResults(n)
	h(lib.Source(), "clean") // @source(results)
}

func crossOther(a, b string) {}
func crossFirst(a, b string) { lib.Sink(a) } // @sink(crossed)

// The same through two functions that call each other, one of which changes the order.
func crossA(n int) (pair, pair) {
	if n <= 0 {
		return crossOther, crossFirst
	}
	x, y := crossB(n - 1)
	return y, x
}

func crossB(n int) (pair, pair) {
	x, y := crossA(n - 1)
	return x, y
}

func Crossed(n int) {
	h, _ := crossA(n)
	h(lib.Source(), "clean") // @source(crossed)
}
