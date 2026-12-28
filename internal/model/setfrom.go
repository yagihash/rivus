package model

import "slices"

// SetFrom says where a rule set that a run uses came from. Who makes a set says it (RuleSet.From), a copy of the set keeps it,
// and what depends on it asks this: RuleSet.Origin is a name to show, and a user's file may be named anything. The zero value
// is a set that is in no run.
type SetFrom int

const (
	FromBuiltin      SetFrom = iota + 1 // shipped with rivus, always read
	FromPack                            // a pack
	FromUser                            // a file of -rules
	FromProject                         // a file of <dir>/.rivus/rules
	FromBodyReplaced                    // made by -body-replaced
	FromDepDepth                        // made by -dep-depth
	FromQuery                           // made by a one-sided query
)

// FileSets are the sets of the rule files of one place (FromUser: those of -rules; FromProject: those of the analysed
// directory), one for each file, in the order of the run: a file that was given twice is one.
func (r *Rules) FileSets(from SetFrom) []*RuleSet {
	var out []*RuleSet
	for _, rs := range r.Sets {
		if rs.From == from && !slices.ContainsFunc(out, func(o *RuleSet) bool { return o.Origin == rs.Origin }) {
			out = append(out, rs)
		}
	}
	return out
}

// packRef is the pack the set is, "" for a set that is not a pack. A user's file may have a `pack:` block too, which does not
// make it one.
func (rs *RuleSet) packRef() string {
	if rs.From != FromPack {
		return ""
	}
	return rs.Pack.Ref()
}
