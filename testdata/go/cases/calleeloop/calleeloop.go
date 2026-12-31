// Package calleeloop holds calls of function values read from a slice or received from a channel, whose candidates the
// call graph of the extractor (VTA) over-approximates: VTA has one node for the elements of all the slices of a type, and
// one for the values sent on all the channels of a type. The comment @calls(...) on a call lists the functions it must
// have as candidates, and no other.
package calleeloop

func first() int  { return 1 }
func second() int { return 2 }
func third() int  { return 3 }

// The closures of the loop are appended to a slice of the function: the call reaches them, not the closures that the
// other functions put in a slice of the same type.
func ForLoop(n int) int {
	var fs []func() int
	for i, v := 0, n; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int { return v })
	}
	return fs[0]() // @calls(ForLoop$1)
}

func RangeLoop(n int) int {
	s := []int{n, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int { return v })
	}
	return fs[0]() // @calls(RangeLoop$1)
}

// A function sent on a channel that the function makes: the receive gets it, not the functions sent on the other channels
// of the same type.
func Chan(n int) int {
	f := func() int { return n }
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	return g() // @calls(Chan$1)
}

// Every function put in the slice is a candidate, wherever it is put (the element that is read is not told apart).
func AppendAndWrite(c bool) int {
	fs := make([]func() int, 0, 2)
	fs = append(fs, first)
	if c {
		fs = append(fs, second)
	}
	fs[0] = first
	return fs[len(fs)-1]() // @calls(first,second)
}

// Every function sent on the channel is a candidate.
func ChanTwo(c bool) int {
	ch := make(chan func() int, 2)
	ch <- first
	if c {
		ch <- second
	}
	close(ch)
	g := <-ch
	return g() // @calls(first,second)
}

// The slice goes to a call, which may put any function in it: the candidates stay those of the call graph.
func SliceEscapes() int {
	fs := []func() int{first}
	fill(fs)
	return fs[0]() // @calls(first,second,third,ForLoop$1,RangeLoop$1,Given$1)
}

func fill(fs []func() int) { fs[0] = third }

// The channel is given to a goroutine that sends on it: the candidates stay those of the call graph.
func ChanEscapes() int {
	ch := make(chan func() int, 1)
	go send(ch)
	g := <-ch
	return g() // @calls(Chan$1,first,second,third)
}

func send(ch chan func() int) { ch <- third }

// The elements of another slice are appended: the candidates stay those of the call graph.
func AppendSpread(gs []func() int) int {
	fs := append([]func() int{first}, gs...)
	return fs[0]() // @calls(first,second,third,ForLoop$1,RangeLoop$1,Given$1)
}

// A slice that is a parameter: the candidates stay those of the call graph.
func Param(fs []func() int) int {
	return fs[0]() // @calls(first,second,third,ForLoop$1,RangeLoop$1,Given$1)
}

// A sub-slice shares the array: the candidates stay those of the call graph.
func SubSlice() int {
	fs := []func() int{first, second}
	gs := fs[1:]
	gs[0] = third
	return fs[1]() // @calls(first,second,third,ForLoop$1,RangeLoop$1,Given$1)
}

// A closure that is called here puts a function in the slice (it captured the variable): the candidates stay those of the
// call graph.
func ClosureAppends() int {
	fs := []func() int{first}
	func() { fs = append(fs, third) }()
	return fs[0]() // @calls(first,second,third,ForLoop$1,RangeLoop$1,Given$1)
}

// A receive in a select is a receive with ok: what is sent on the channel, by a send statement or by a send case of a
// select, is what is called.
func SelectRecv() int {
	ch := make(chan func() int, 1)
	ch <- first
	select {
	case g := <-ch:
		return g() // @calls(first)
	default:
		return 0
	}
}

func SelectSend() int {
	ch := make(chan func() int, 2)
	ch <- first
	select {
	case ch <- third:
	default:
	}
	select {
	case g := <-ch:
		return g() // @calls(first,third)
	default:
		return 0
	}
}

func Given() {
	Param([]func() int{func() int { return 4 }})
}
