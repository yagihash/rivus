package probe

import (
	"strconv"
	"strings"
)

// flow is data going from a position of a function to another, or to a sink.
type flow struct{ from, to string }

const (
	recvPosition  = "recv"
	throwPosition = "throw"
	globalPrefix  = "global "
	sinkPrefix    = "sink:"
)

func argPosition(i int) string    { return "arg" + strconv.Itoa(i) }
func resultPosition(i int) string { return "result" + strconv.Itoa(i) }

func (f flow) isSink() bool { return strings.HasPrefix(f.to, sinkPrefix) }

// froms are the positions that data can come from: the receiver, then the arguments.
func (t target) froms() []string {
	var out []string
	if t.recv {
		out = append(out, recvPosition)
	}
	for i := range t.params {
		out = append(out, argPosition(i))
	}
	return out
}

// position names the parameter i of the function, the receiver being the first where there is one; "" for what is not a
// parameter of the signature (a captured variable).
func (t target) position(i int) string {
	if t.recv {
		if i == 0 {
			return recvPosition
		}
		i--
	}
	if i < 0 || i >= t.params {
		return ""
	}
	return argPosition(i)
}
