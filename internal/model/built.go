package model

// Build is Parse for a rule set that was put together in code and not read from a rule file: it says where the set
// comes from, gives every rule its origin and checks the whole as a file is checked. builtin is for the sets that stand
// for files rivus embeds.
func Build(rs RuleSet, origin string, builtin bool) (*RuleSet, error) {
	rs.Origin, rs.builtin = origin, builtin
	rs.fillOrigins()
	if err := rs.validate(); err != nil {
		return nil, err
	}
	return &rs, nil
}
