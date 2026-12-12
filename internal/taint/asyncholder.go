package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/sg"
)

// asyncHolder reports whether v is an object of dart:async that takes values in (a StreamController, a Completer) and is not
// pointer-like in the IR: a load of a field that holds one is the field itself. What a call writes to the loaded value
// (`dl.add(x)`) is written to the field as well, and so is seen by the other loads of the same field (`dl.stream.listen(cb)`
// in another method) and by the callers of the method that wrote it.
func asyncHolder(v *sg.Value) bool {
	t := string(v.Type)
	return strings.HasPrefix(t, "dart:async#StreamController") || strings.HasPrefix(t, "dart:async#Completer")
}
