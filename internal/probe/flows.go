package probe

import (
	"go/types"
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

// positionType is the type of the parameter i of the function, counted as position does.
func (t target) positionType(i int) types.Type {
	if t.recv {
		if i == 0 {
			return t.sig.Recv().Type()
		}
		i--
	}
	if i < 0 || i >= t.params {
		return types.Typ[types.Invalid]
	}
	return t.sig.Params().At(i).Type()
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
