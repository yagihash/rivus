package taint

import (
	"fmt"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// unresolvedField says why the names of a field cannot tell a part of a value of type t apart, and "" where they can: a
// name that no instruction of the program uses, or (byType) one that the type does not declare.
func (s *state) unresolvedField(t ir.TypeID, names []string, byType bool) string {
	if bad := s.eng.unknownFieldNames(names); len(bad) > 0 {
		return fmt.Sprintf("which is no field the program has (%s)", strings.Join(bad, ", "))
	}
	if byType {
		if typ, name, ok := s.eng.undeclaredField(t, names); ok {
			return fmt.Sprintf("but %s declares no field %s", typ, name)
		}
	}
	return ""
}

// destField is the path below v that a flow into the field to.Field writes. As for a flow from a field, a name that is not
// there writes the value whole, and the note says so. A numbered field is written as it is.
func (s *state) destField(cc *callCtx, to model.Selector, v *sg.Value) (string, *Uncertainty) {
	names := to.FieldPath()
	if names == nil || v == nil {
		return to.Field, nil
	}
	why := s.unresolvedField(v.Type, names, true)
	if why == "" {
		return to.Field, nil
	}
	return "", s.newNote(cc.in, KindFieldUnresolved,
		fmt.Sprintf("the model of %s names the field %s, %s: the flow writes the value whole", cc.sym, strings.Join(names, "."), why), cc.sym)
}

// fieldDests are the places below locs of the field that a flow writes (Selector.Field). A read of a field below a field that
// is a pointer goes through "*" (`/P/*/G`), and the types are not always listed to say which field is one, so a path of
// names is written with and without it at each step. Paths that the depth limit makes one are kept once, which also bounds
// their number. A numbered field is one path, as it is.
func (s *state) fieldDests(locs []Loc, to model.Selector) []Loc {
	names := to.FieldPath()
	if names == nil {
		return suffixField(locs, to.Field)
	}
	paths := []string{names[0]}
	for _, n := range names[1:] {
		var next []string
		seen := map[string]bool{}
		for _, p := range paths {
			for _, q := range []string{pathJoin(p, n), pathJoin(pathJoin(p, "*"), n)} {
				if key, _ := s.trunc("/"+q, s.k()); !seen[key] {
					seen[key] = true
					next = append(next, q)
				}
			}
		}
		paths = next
	}
	var out []Loc
	for _, p := range paths {
		out = append(out, suffix(locs, p)...)
	}
	return out
}
