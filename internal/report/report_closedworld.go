package report

import (
	"fmt"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
)

// ClosedWorld says that the extractor made calls direct on a closed world, and what it did not read (summary.closed_world).
// The Dart extractor takes a call of an instance member of a class of the project that has one candidate among the code that was
// read as a direct call: nothing that is read subclasses the class, and a dependency cannot (it does not import the project). Code
// that is not read could. The numbers are of the input and the flags, not of the code that was not read: they are what rivus
// left out, so a reader can tell whether the assumption is likely to hold. Absent when no call was made direct this way.
type ClosedWorld struct {
	// Calls is how many calls were made direct on the assumption.
	Calls int `json:"calls"`
	// CallsWithEvidence is how many of them carry a closed_world_assumed note: what was read speaks against the assumption.
	CallsWithEvidence int `json:"calls_with_evidence,omitempty"`
	// Evidence names what was read that speaks against it: "part_not_read" (a part file that is not there),
	// "package_config" (a package_config.json that is not there or old), "dependency_not_allowed" (a dependency that was refused),
	// "conditional_import_not_read" (the file of a configuration of a conditional import that was not chosen, and was not read).
	Evidence []string `json:"evidence,omitempty"`
	// What was not read, which could subclass a class of the project (each absent when 0 or false).
	TestFilesNotRead    int      `json:"test_files_not_read,omitempty"`
	SkippedDirs         int      `json:"skipped_dirs,omitempty"`
	SkippedDirNames     []string `json:"skipped_dir_names,omitempty"`
	UnreadPackages      int      `json:"unread,omitempty"`
	RefusedDependencies int      `json:"dependencies_refused,omitempty"`
	// UnreadConfigurations is how many files that a conditional import names for a configuration that was not chosen were not read.
	UnreadConfigurations int  `json:"unread_configurations,omitempty"`
	DependenciesNotRead  bool `json:"no_deps,omitempty"`
	BodyReplacedPackages int  `json:"body_replaced_packages,omitempty"`
	BodyReplacedTypes    int  `json:"body_replaced_types,omitempty"`
	// Note is the sentence that says it.
	Note string `json:"note"`
}

// ClosedWorldOf builds the note. calls and doubted are the counts of the reader (ir.Program.ClosedWorldCalls and
// ClosedWorldDoubted); noDeps, replaced and replacedTypes (the declarations of -body-replaced and of the rule files) are what the run was told, and
// depsNotRead how many dependencies were left out by -own-packages-only.
// Deterministic: the numbers and the names it reads are those of the input and the flags. Nil when calls is 0.
func ClosedWorldOf(calls, doubted int, errs []ir.LoadError, ts *ir.TestsSkipped, noDeps bool, replaced, replacedTypes, depsNotRead int) *ClosedWorld {
	if calls == 0 {
		return nil
	}
	c := &ClosedWorld{Calls: calls, CallsWithEvidence: doubted, DependenciesNotRead: noDeps || depsNotRead > 0, BodyReplacedPackages: replaced, BodyReplacedTypes: replacedTypes}
	if ts != nil {
		c.TestFilesNotRead = ts.Files
		c.SkippedDirs = ts.SkippedDirs
		c.SkippedDirNames = ts.SkippedDirNames
	}
	var part, config, conditional bool
	for _, e := range errs {
		if strings.HasPrefix(e.Message, ir.ConditionalImportNotReadPrefix) {
			conditional = true
			c.UnreadConfigurations++
			continue
		}
		if !e.Unread {
			continue
		}
		c.UnreadPackages++
		switch {
		case strings.HasPrefix(e.Message, ir.PartNotReadPrefix):
			part = true
		case strings.HasPrefix(e.Message, ir.PackageConfigMissingPrefix), strings.HasPrefix(e.Message, ir.PackageConfigOldPrefix):
			config = true
		case strings.HasPrefix(e.Message, ir.DependencyNotAllowedPrefix):
			c.RefusedDependencies++
		}
	}
	if part {
		c.Evidence = append(c.Evidence, "part_not_read")
	}
	if conditional {
		c.Evidence = append(c.Evidence, "conditional_import_not_read")
	}
	if config {
		c.Evidence = append(c.Evidence, "package_config")
	}
	if c.RefusedDependencies > 0 {
		c.Evidence = append(c.Evidence, "dependency_not_allowed")
	}
	var not []string
	if c.TestFilesNotRead > 0 {
		not = append(not, fmt.Sprintf("%d test files", c.TestFilesNotRead))
	}
	if c.SkippedDirs > 0 {
		not = append(not, fmt.Sprintf("%d skipped directories", c.SkippedDirs))
	}
	if c.UnreadPackages > 0 {
		not = append(not, fmt.Sprintf("%d unread packages or files (summary.unread)", c.UnreadPackages))
	}
	if c.RefusedDependencies > 0 {
		not = append(not, fmt.Sprintf("%d refused dependencies", c.RefusedDependencies))
	}
	if c.UnreadConfigurations > 0 {
		not = append(not, fmt.Sprintf("%d files of conditional imports", c.UnreadConfigurations))
	}
	if noDeps {
		not = append(not, "the dependencies (-no-deps)")
	}
	if depsNotRead > 0 {
		not = append(not, fmt.Sprintf("%d dependencies that -own-packages-only left out (summary.dependencies_not_read)", depsNotRead))
	}
	if replaced > 0 {
		not = append(not, fmt.Sprintf("%d packages whose body is replaced by a model", replaced))
	}
	if c.BodyReplacedTypes > 0 {
		not = append(not, fmt.Sprintf("%d types whose methods are replaced by a model", c.BodyReplacedTypes))
	}
	c.Note = fmt.Sprintf("%d calls of the members of classes of the project were made direct, on the assumption that the code that was read holds every class that overrides the member", calls)
	if len(not) > 0 {
		c.Note += "; not read: " + strings.Join(not, ", ")
	} else {
		c.Note += "; everything of the project was read"
	}
	if doubted > 0 {
		c.Note += fmt.Sprintf("; %d of the calls carry closed_world_assumed, because what was read speaks against it (%s)", doubted, strings.Join(c.Evidence, ", "))
	}
	return c
}
