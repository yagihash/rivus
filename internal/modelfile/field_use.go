package modelfile

import (
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
)

// A `field:` row with `used_as` makes an assignment to the field a sink. The field is the type and then the names below
// it, as in the path of a function's `at: arg0.URL.Host` (`net/http.Request.URL.Host`): where the type ends is told by
// the types of the program (internal/sites). The place of such a use is what is assigned, `at: value`; or, with
// `on: return`, a parameter of the function that is assigned (`at: arg0.URL.Host`), read when that function returns.

// fieldUseAt is how the position of a use of a field is written.
const fieldUseAt = "value"

// onReturn is the one value of `on`.
const onReturn = "return"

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
		if on := o.get("on"); on != nil {
			u.OnReturn = true
			if s, ok := r.str(on, "on", kindWord); ok && s != onReturn {
				r.errorf(CodeValue, on, "write `on: "+onReturn+"`", "`on` is %q", s)
			}
			r.exitPlace(o, &u)
		} else if at := o.need("at"); at != nil {
			if s, ok := r.str(at, "at", kindWord); ok && s != fieldUseAt {
				r.errorf(CodePosition, at, "write `at: "+fieldUseAt+"`", "a use of a field is at what is assigned to it, not at %q", s)
			}
		}
		o.done() // a condition is about a call, and a `store` about a datastore: a field takes neither
		out = append(out, u)
	}
	return out
}

// exitPlace reads `at` of a use with `on: return`: a parameter of the assigned function, whole or a field below it.
func (r *reader) exitPlace(o *object, u *Use) {
	at := o.need("at")
	p := r.position(at, "at", slotUseAt)
	if p == nil {
		return
	}
	u.At = *p
	if p.Base != BaseArg || slices.ContainsFunc(p.Steps, func(s string) bool { return !strings.HasPrefix(s, ".") || strings.ContainsAny(s, `[]"*`) }) {
		r.errorf(CodePosition, at, "write a parameter of the function, such as `arg0` or `arg0.URL.Host`",
			"%q is not a parameter of the assigned function, or a field below one", p.Text)
	}
}
