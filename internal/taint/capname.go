package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/sg"
)

// closureName is the name of a closure that the steps of its cells are made of (capBase). The order of the access paths
// decides what the capped expansions reach, so the name must be the same wherever the project is.
type closureName string

// nameOfClosure is the ID of the closure without the directory of the project: the ID of a Dart function of the project
// holds the absolute URI of its file ("file:///dir/lib/a.dart#f$1"), which is replaced by the file of its position,
// relative to the project ("file:lib/a.dart#f$1"). Any other ID stays as it is.
func nameOfClosure(fn *sg.Func) closureName {
	uri, frag, ok := strings.Cut(fn.ID, "#")
	if ok && strings.HasPrefix(uri, "file:") && fn.Pos.File != "" && strings.HasSuffix(uri, "/"+fn.Pos.File) {
		return closureName("file:" + fn.Pos.File + "#" + frag)
	}
	return closureName(fn.ID)
}

// closureOfID is nameOfClosure for a function value that only names its function.
func (s *state) closureOfID(id string) closureName {
	if fn := s.eng.prog.ByID[id]; fn != nil {
		return nameOfClosure(fn)
	}
	return closureName(id)
}
