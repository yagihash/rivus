package model

import "slices"

// Clone is a set whose fields and rows can be changed without changing rs: every slice of the set is its own. What is inside a
// row (its labels, its positions) is shared, and is not written after Build.
func (rs *RuleSet) Clone() *RuleSet {
	out := *rs
	out.ReadImplsOf = slices.Clone(rs.ReadImplsOf)
	out.Sources = slices.Clone(rs.Sources)
	out.Sinks = slices.Clone(rs.Sinks)
	out.Sanitizers = slices.Clone(rs.Sanitizers)
	out.Propagators = slices.Clone(rs.Propagators)
	out.Globals = slices.Clone(rs.Globals)
	out.Runs = slices.Clone(rs.Runs)
	out.Roles = slices.Clone(rs.Roles)
	out.ConfigReads = slices.Clone(rs.ConfigReads)
	out.BodyReplaced = slices.Clone(rs.BodyReplaced)
	out.BodyReplacedTypes = slices.Clone(rs.BodyReplacedTypes)
	out.VerifiedVersions = slices.Clone(rs.VerifiedVersions)
	out.ReadAnyway = slices.Clone(rs.ReadAnyway)
	out.ReadAnywayTypes = slices.Clone(rs.ReadAnywayTypes)
	out.Unreceived = slices.Clone(rs.Unreceived)
	out.Idle = slices.Clone(rs.Idle)
	return &out
}
