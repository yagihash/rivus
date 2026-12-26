package packs

import (
	"slices"

	"github.com/yagihash/rivus/internal/model"
)

// profile is all that choosing a pack needs to know about it. It is made once, when the pack is loaded (profileOf, the only place
// that looks into the rule set of a pack), so that the choice does not depend on the shape of the pack's file.
type profile struct {
	// ref is lang/name.
	ref  string
	name string
	lang string
	// libraries are the libraries whose use loads the pack.
	libraries []string
	// verified are the ranges of versions that the rows were checked against.
	verified []model.VerifiedVersion
	// packages and types are the bodies that the pack replaces.
	packages []model.BodyReplaced
	types    []model.BodyReplacedType
	// onlyReplaces says that the pack is a replacement pack: it replaces bodies and has no source and no sink.
	onlyReplaces bool
}

// profileOf makes the profile of a rule set that has a `pack:` block.
func profileOf(rs *model.RuleSet) profile {
	return profile{
		ref:          rs.Pack.Ref(),
		name:         rs.Pack.Name,
		lang:         rs.Pack.Lang,
		libraries:    slices.Clone(rs.Pack.Dependencies),
		verified:     slices.Clone(rs.VerifiedVersions),
		packages:     slices.Clone(rs.BodyReplaced),
		types:        slices.Clone(rs.BodyReplacedTypes),
		onlyReplaces: len(rs.BodyReplaced)+len(rs.BodyReplacedTypes) > 0 && len(rs.Sources) == 0 && len(rs.Sinks) == 0,
	}
}
