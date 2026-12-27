package modelfile

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

//go:embed current_labels.yaml
var currentLabelsYAML []byte

// currentNames is the table of current_labels.yaml.
var currentNames = func() map[Role]map[string]string {
	var v struct {
		Sources map[string]string `yaml:"value_from"`
		Checks  map[string]string `yaml:"checks"`
	}
	if err := yaml.Unmarshal(currentLabelsYAML, &v); err != nil {
		panic(fmt.Sprintf("modelfile: current_labels.yaml: %v", err))
	}
	return map[Role]map[string]string{RoleSource: v.Sources, RoleCheck: v.Checks}
}()

// currentName is the name that the analysis has for the label.
func currentName(role Role, label string) (string, bool) {
	if strings.Contains(label, "/") { // a user's own: no bundled label has a slash
		return label, true
	}
	name, ok := currentNames[role][label]
	return name, ok
}

// unlisted is a label of value_from, not in listed, that the analysis calls the same as label; "" where there is none.
func unlisted(label string, listed []string) string {
	name, _ := currentName(RoleSource, label)
	for _, other := range slices.Sorted(maps.Keys(currentNames[RoleSource])) {
		if currentNames[RoleSource][other] == name && !slices.Contains(listed, other) {
			return other
		}
	}
	return ""
}

// sortedSet is the names sorted, each once.
func sortedSet(names []string) []string {
	slices.Sort(names)
	return slices.Compact(names)
}
