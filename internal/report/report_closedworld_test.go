package report

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

func TestClosedWorldOf(t *testing.T) {
	if got := ClosedWorldOf(0, 0, nil, nil, true, 3, 0, 0); got != nil {
		t.Errorf("no call made direct, and the note is there: %+v", got)
	}
	// nothing speaks against it: the count, what was not read, and no evidence
	got := ClosedWorldOf(7, 0, []ir.LoadError{{Package: "x", Message: "a type error", Unread: true}},
		&ir.TestsSkipped{Files: 4, SkippedDirs: 1, SkippedDirNames: []string{"build"}}, true, 2, 0, 0)
	if got.Calls != 7 || got.CallsWithEvidence != 0 || len(got.Evidence) != 0 || got.TestFilesNotRead != 4 || got.SkippedDirs != 1 ||
		got.UnreadPackages != 1 || !got.DependenciesNotRead || got.BodyReplacedPackages != 2 {
		t.Errorf("counts: %+v", got)
	}
	for _, want := range []string{"7 calls", "4 test files", "1 skipped directories", "1 unread", "-no-deps", "2 packages"} {
		if !strings.Contains(got.Note, want) {
			t.Errorf("the note does not say %q: %s", want, got.Note)
		}
	}
	if strings.Contains(got.Note, "closed_world_assumed") {
		t.Errorf("the note speaks of a sign that there is none of: %s", got.Note)
	}
	// the signs, each by what the extractor writes, in a fixed order
	errs := []ir.LoadError{
		{Package: "d", Message: ir.DependencyNotAllowedPrefix + ": x", Unread: true},
		{Package: ".", Message: ir.PackageConfigOldPrefix + ": y", Unread: true},
		{Package: "lib/a.dart", Message: ir.PartNotReadPrefix + ": z", Unread: true},
		{Package: "lib/main.dart", Message: ir.ConditionalImportNotReadPrefix + ": w"},
	}
	got = ClosedWorldOf(3, 3, errs, nil, false, 0, 0, 0)
	want := []string{"part_not_read", "conditional_import_not_read", "package_config", "dependency_not_allowed"}
	if strings.Join(got.Evidence, " ") != strings.Join(want, " ") {
		t.Errorf("evidence = %v, want %v", got.Evidence, want)
	}
	if got.UnreadConfigurations != 1 || got.RefusedDependencies != 1 || got.UnreadPackages != 3 {
		t.Errorf("counts of the signs: %+v", got)
	}
	if !strings.Contains(got.Note, "3 of the calls carry closed_world_assumed") {
		t.Errorf("the note does not say that the calls carry the note: %s", got.Note)
	}
}

// Dependencies that -own-packages-only leaves out are dependencies that were not read, though -no-deps was not given.
func TestClosedWorldOfDependenciesLeftOut(t *testing.T) {
	got := ClosedWorldOf(1, 0, nil, nil, false, 0, 0, 2)
	if !got.DependenciesNotRead || !strings.Contains(got.Note, "2 dependencies that -own-packages-only left out") {
		t.Errorf("%+v", got)
	}
}
