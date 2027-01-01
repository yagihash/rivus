package taint

import (
	"slices"
	"strings"
	"sync"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// A class of the program can be a Future itself (it implements dart:async#Future), and hold what it gives in fields of its own. What
// `await` gives for such an object is not one of its fields, and rivus does not run its `then` to learn which one it is. So where a
// flow with same_shape passes on what a future gives, what the object holds in those fields is moved as a whole as well.

const dartFuture = "dart:async#Future"

// sdkClasses is what the classes of the program that are types of the SDK too may hold in ways of their own.
type sdkClasses struct {
	once sync.Once
	// any says that there is such a class: an object that only a parameter stands for may be of it.
	any bool
	// futureFields are the names of the fields that an object of a class that is a Future may have: declared by the class or by one of
	// its supertypes.
	futureFields map[string]bool
}

func (c *sdkClasses) of(p *ir.Program) *sdkClasses {
	c.once.Do(func() {
		c.any = len(sdkSubtypes(p)) > 0
		sup, sub := superSubEdges(p)
		fields := map[string][]ir.FieldInfo{}
		for _, t := range p.Types {
			fields[string(t.ID)] = t.Fields
		}
		c.futureFields = map[string]bool{}
		for t := range reach(dartFuture, sub) {
			for x := range reach(t, sup) {
				for _, f := range fields[x] {
					c.futureFields[f.Name] = true
				}
			}
		}
	})
	return c
}

// passesOnFuture says whether the source of a move is a future whose value goes on: the receiver of a method of Future, or each
// element of a list (`Future.wait`).
func passesOnFuture(sym string, from model.Selector) bool {
	return from.Cell == "[]" || from.Kind == model.SelRecv && strings.HasPrefix(sym, dartFuture+".")
}

// moveWrappedFutures puts what the sources hold in the fields of a Future of the program to dsts, as a whole. What comes from a
// parameter goes whole too, wherever in the source it was put (an element of a list literal is below "*"): which object it is, only
// the caller knows.
func (s *state) moveWrappedFutures(srcs, dsts []Loc, hop func(d Loc) func(found) *why) {
	c := s.eng.sdkClasses.of(s.eng.prog.IR)
	if !c.any {
		return
	}
	for _, sl := range srcs {
		wrapped := slices.DeleteFunc(s.flatten([]Loc{sl}), func(f found) bool {
			return f.E.Kind != Param && !throughField(f.Rel, c.futureFields)
		})
		for _, d := range dsts {
			s.put(d, wrapped, hop(d))
		}
	}
}

// throughField says whether the path goes through a field of one of the names.
func throughField(rel string, names map[string]bool) bool {
	for i := 0; i < len(rel); {
		seg, end := segAt(rel, i)
		if names[seg] {
			return true
		}
		i = end
	}
	return false
}
