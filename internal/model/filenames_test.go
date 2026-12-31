package model_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// Sets that know their files by number are ordered, and told a language, as if they had the names: a number sorts
// before every name that rivus ships, the path need not.
func TestMergeNamedOrdersByTheNames(t *testing.T) {
	t.Parallel()
	set := func(file string) *model.RuleSet {
		rs, err := model.Build(model.RuleSet{
			Name:              file,
			BodyReplaced:      []model.BodyReplaced{{Package: "example.com/p", Reason: "r"}},
			BodyReplacedTypes: []model.BodyReplacedType{{Type: "example.com/p.T", Reason: "r"}},
			VerifiedVersions:  []model.VerifiedVersion{{Package: "example.com/p"}},
		}, file, false)
		if err != nil {
			t.Fatal(err)
		}
		return rs
	}
	names := model.NewFileNames(strings.NewReplacer("#file000000", "rivus/dart/mine.yaml", "#file000001", "zz.yaml"))
	rules := model.MergeNamed(names, set("#file000001"), set("middle.yaml"), set("#file000000"))

	want := []string{"middle.yaml", "rivus/dart/mine.yaml", "zz.yaml"}
	var declared, types, verified, langs []string
	for _, d := range rules.Declared {
		declared = append(declared, rules.Written(d.Source))
	}
	for _, d := range rules.DeclaredTypes {
		types = append(types, rules.Written(d.Source))
	}
	for _, v := range rules.Verified {
		verified = append(verified, rules.Written(v.Source))
		langs = append(langs, v.Lang)
	}
	for what, got := range map[string][]string{"declarations": declared, "types": types, "verified": verified} {
		if !slices.Equal(got, want) {
			t.Errorf("%s of %q, want %q", what, got, want)
		}
	}
	if wantLangs := []string{"", "dart", ""}; !slices.Equal(langs, wantLangs) {
		t.Errorf("languages %q, want %q", langs, wantLangs)
	}
}
