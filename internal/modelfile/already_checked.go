package modelfile

// alreadyChecked reads `already_checked` of an item of `value_from`: a list of the checks that the value has from the
// start, each with `guaranteed_by`, the reason that it needs no function to check it.
func (r *reader) alreadyChecked(o *object) []CheckedUse {
	var out []CheckedUse
	for _, n := range r.list(o.get("already_checked"), "already_checked", true) {
		c, ok := r.object(n, "an item of already_checked")
		if !ok {
			continue
		}
		u := CheckedUse{Label: r.labelAt(c, RoleCheck, false), line: n.Line}
		u.GuaranteedBy, _ = c.needText("guaranteed_by", kindFree)
		c.done()
		out = append(out, u)
	}
	return out
}
