package modelfile

import (
	"slices"

	"go.yaml.in/yaml/v4"
)

// alreadyChecked refuses `already_checked` in an item of `value_from`: the name is kept for the labels of checks that
// a value has from the start, and nothing of it reaches the analysis. What is written under it is not read, so that
// one mistake has one error.
func (r *reader) alreadyChecked(o *object) {
	const key = "already_checked"
	i := slices.IndexFunc(o.keys, func(k *yaml.Node) bool { return k.Value == key })
	if i < 0 {
		return
	}
	// The key is taken out of the object, not asked for: the hint of an unknown key beside it lists what was asked for.
	k := o.keys[i]
	o.keys = slices.Delete(o.keys, i, i+1)
	r.errorf(CodeNotYetUsable, k, "take `"+key+"` out", "`%s` cannot be used in this version of rivus yet", key)
}
