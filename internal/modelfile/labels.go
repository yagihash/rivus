package modelfile

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Role is what a label says about a value. A label has one role.
type Role int

// The roles.
const (
	RoleSource Role = iota // value_from
	RoleCheck              // adds_check, removes_check and the rules' *_when_checked
	RoleUse                // used_as
)

func (r Role) String() string {
	switch r {
	case RoleSource:
		return "value_from"
	case RoleCheck:
		return "checks"
	}
	return "used_as"
}

// Label is one name of a role.
type Label struct {
	Name     string `yaml:"name"`
	Means    string `yaml:"means"`
	Reserved bool   `yaml:"reserved"` // a check that the engine adds and that hides without being written
}

//go:embed labels.yaml
var labelsYAML []byte

// vocabulary is the bundled labels of each role.
var vocabulary = func() map[Role][]Label {
	var v struct {
		Sources []Label `yaml:"value_from"`
		Checks  []Label `yaml:"checks"`
		Uses    []Label `yaml:"used_as"`
	}
	if err := yaml.Unmarshal(labelsYAML, &v); err != nil {
		panic(fmt.Sprintf("modelfile: labels.yaml: %v", err))
	}
	return map[Role][]Label{RoleSource: v.Sources, RoleCheck: v.Checks, RoleUse: v.Uses}
}()

// Reserved are the checks that hide without being written.
func Reserved() []string {
	var out []string
	for _, l := range vocabulary[RoleCheck] {
		if l.Reserved {
			out = append(out, l.Name)
		}
	}
	return out
}

// ReservedOnlyUses are the uses that a reserved check hides at when a rule does not write it; nil: every use. A URL with
// a fixed host put into an SQL statement is still a finding, and so is one that a redirect is given: a path can make a
// relative URL name another host there.
func ReservedOnlyUses(check string) []string {
	if check == "url.host_fixed" {
		return []string{"url.request_target", "network.address"}
	}
	return nil
}

// Hiding is one check that keeps a rule from reporting.
type Hiding struct {
	Check    string
	Written  bool     // the rule names it; false: it is reserved and hides by default
	OnlyUses []string // nil: at every use
}

// HidingChecks are the checks that hide a finding of a rule: those it names, and the reserved ones that it does not.
// alsoReport takes a check out, however it came in.
func HidingChecks(notReported, alsoReport []string) []Hiding {
	var out []Hiding
	for _, c := range notReported {
		if !slices.Contains(alsoReport, c) {
			out = append(out, Hiding{Check: c, Written: true})
		}
	}
	for _, c := range Reserved() {
		if !slices.Contains(alsoReport, c) && !slices.Contains(notReported, c) {
			out = append(out, Hiding{Check: c, OnlyUses: ReservedOnlyUses(c)})
		}
	}
	return out
}

// userLabelName says whether s is a name that a user may give a label: organization/area.thing.
func userLabelName(s string) bool {
	org, rest, ok := strings.Cut(s, "/")
	area, thing, dot := strings.Cut(rest, ".")
	return ok && dot && labelWord(org) && labelWord(area) && thing != "" && !strings.HasPrefix(thing, ".") && !strings.HasSuffix(thing, ".") && labelWord(strings.ReplaceAll(thing, ".", ""))
}

func labelWord(s string) bool {
	return s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyz0123456789_-") == ""
}

// closest is the name of names that s is most likely a slip for, or "".
func closest(s string, names []string) string {
	best, at := "", 4
	for _, n := range names {
		if d := distance(s, n); d < at {
			best, at = n, d
		}
	}
	return best
}

func distance(a, b string) int {
	if len(a) > 100 {
		return len(a)
	}
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(a); i++ {
		diag := row[0]
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			diag, row[j] = row[j], min(row[j]+1, row[j-1]+1, diag+cost)
		}
	}
	return row[len(b)]
}
