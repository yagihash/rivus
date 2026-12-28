package modelfile

import (
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
)

// A `field:` row with `used_as` makes an assignment to the field a sink. The field is the type and then the names below
// it, as in the path of a function's `at: arg0.URL.Host` (`net/http.Request.URL.Host`): where the type ends is told by
// the types of the program (internal/sites). The one place of such a use is what is assigned, `at: value`.

// fieldUseAt is how the position of a use of a field is written.
const fieldUseAt = "value"

// fieldUses reads `used_as` of a `field:` row.
func (r *reader) fieldUses(v, nameNode *yaml.Node, name, language string) []Use {
	switch rest := strings.ReplaceAll(name, model.MajorWildcard, ""); {
	case language != "go":
		r.errorf(CodeValue, v, "take `used_as` out", "an assignment to a field is a sink only in Go")
	case strings.ContainsAny(rest, "*[\""):
		r.errorf(CodeValue, nameNode, "write the type and the names of the fields, such as `net/http.Request.URL.Host`",
			"%q: a field that is used (`used_as`) is named by names alone (no `*`, `[]` or quotes)", name)
	}
	var out []Use
	for _, n := range r.list(v, "used_as", true) {
		o, ok := r.object(n, "an item of used_as")
		if !ok {
			continue
		}
		u := Use{Label: r.labelAt(o, RoleUse, false), At: Position{Base: BaseValue, Text: fieldUseAt}}
		if at := o.need("at"); at != nil {
			if s, ok := r.str(at, "at", kindWord); ok && s != fieldUseAt {
				r.errorf(CodePosition, at, "write `at: "+fieldUseAt+"`", "a use of a field is at what is assigned to it, not at %q", s)
			}
		}
		o.done() // a condition is about a call, and a `store` about a datastore: a field takes neither
		out = append(out, u)
	}
	return out
}
