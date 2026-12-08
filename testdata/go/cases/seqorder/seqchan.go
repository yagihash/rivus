package seqorder

import "example.com/cases/lib"

// A channel that is given to another function (a `go` statement, a call, a closure). The sends are counted across the
// functions: the N cases have one send, not in a loop; in the U cases the order of the sends can change what is received.

func sendOnly(ch chan string, v string) { ch <- v }

// the same, for the cases that only this function is given a channel by (the other cases give it channels that are not made here)
func sendN(ch chan string, v string) { ch <- v }

func recvOnly(ch chan string, done chan string) { done <- <-ch }

// the send is in a goroutine that gets the channel as an argument
func ChanGoArgsN() {
	ch := make(chan string)
	go sendN(ch, lib.Source())
	lib.Sink(<-ch)
}

// the send is in a goroutine that is a closure capturing the channel
func ChanGoCaptureN() {
	ch := make(chan string)
	v := lib.Source()
	go func() { ch <- v }()
	lib.Sink(<-ch)
}

// an ordinary call that sends
func ChanCallN() {
	ch := make(chan string, 1)
	sendN(ch, lib.Source())
	lib.Sink(<-ch)
}

// the send is in the caller, the receive in a goroutine that sends the result on another channel
func ChanHandoffN() {
	ch := make(chan string)
	done := make(chan string)
	go recvOnly(ch, done)
	select {
	case ch <- lib.Source():
	}
	lib.Sink(<-done)
}

func relay(ch chan string, v string) { sendN(ch, v) }

// the channel goes down two calls
func ChanNestedN() {
	ch := make(chan string, 1)
	go relay(ch, lib.Source())
	lib.Sink(<-ch)
}

// a send in the goroutine and a send in the caller
func ChanGoTwoSendsU() {
	ch := make(chan string, 2)
	go sendOnly(ch, lib.Source())
	ch <- "b"
	lib.Sink(<-ch)
}

func sendTwice(ch chan string, v string) {
	ch <- "a"
	ch <- v
}

// two sends in the function that is given the channel
func ChanCallTwoSendsU() {
	ch := make(chan string, 2)
	go sendTwice(ch, lib.Source())
	lib.Sink(<-ch)
}

func sendLoop(ch chan string, v string, n int) {
	for i := 0; i < n; i++ {
		ch <- v
	}
}

// the send is in a loop of the function that is given the channel
func ChanGoLoopSendU(n int) {
	ch := make(chan string, 2)
	go sendLoop(ch, lib.Source(), n)
	lib.Sink(<-ch)
}

// two goroutines send
func ChanTwoGoroutinesU() {
	ch := make(chan string, 2)
	go sendOnly(ch, lib.Source())
	go sendOnly(ch, "b")
	lib.Sink(<-ch)
}

// the goroutine is started in a loop
func ChanGoInLoopU(n int) {
	ch := make(chan string, 2)
	for i := 0; i < n; i++ {
		go sendOnly(ch, lib.Source())
	}
	lib.Sink(<-ch)
}

// a closure that sends is called twice
func ChanClosureTwiceU() {
	ch := make(chan string, 2)
	v := lib.Source()
	f := func() { ch <- v }
	f()
	f()
	lib.Sink(<-ch)
}

type holder struct{ ch chan string }

// the channel is stored: another function may send to it
func ChanStoredU() {
	ch := make(chan string, 1)
	h := &holder{ch}
	go sendOnly(h.ch, lib.Source())
	lib.Sink(<-ch)
}

// the channel is given back
func makeChan() chan string { return make(chan string, 1) }

func ChanReturnedU() {
	ch := makeChan()
	go sendOnly(ch, lib.Source())
	lib.Sink(<-ch)
}

type sender interface {
	send(ch chan string, v string)
}

type plainSender struct{}

func (plainSender) send(ch chan string, v string) { ch <- v }

// the channel is given through an interface: the callee is not known
func ChanIfaceU(s sender) {
	ch := make(chan string, 1)
	s.send(ch, lib.Source())
	lib.Sink(<-ch)
}

func recurse(ch chan string, v string, n int) {
	if n == 0 {
		ch <- v
		return
	}
	recurse(ch, v, n-1)
}

// the function that is given the channel calls itself
func ChanRecursiveU(n int) {
	ch := make(chan string, 1)
	recurse(ch, lib.Source(), n)
	lib.Sink(<-ch)
}

// the function that sends is also called with another channel: only the channel that is given matters, so this one is N
func ChanSharedFuncN() {
	ch := make(chan string, 1)
	o := make(chan string, 1)
	go sendN(ch, lib.Source())
	go sendN(o, "b")
	lib.Sink(<-ch)
}

// a variable that the goroutine reads is written by the caller after the `go`: which value it sees depends on the order
func ChanCaptureWrittenLaterU() {
	ch := make(chan string)
	s := "safe"
	go func() { lib.Sink(s); ch <- "x" }()
	s = lib.Source()
	<-ch
}
