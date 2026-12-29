package model

// Build makes a rule set of rows that were put together in code (what a model or rule file says is turned into such
// rows): it says where the set comes from, gives every rule its origin and checks what the reader of the rows cannot
// (validate). builtin is for the sets that stand for files rivus embeds.
func Build(rs RuleSet, origin string, builtin bool) (*RuleSet, error) {
	rs.Origin, rs.builtin = origin, builtin
	rs.fillOrigins()
	if err := rs.validate(); err != nil {
		return nil, err
	}
	return &rs, nil
}
