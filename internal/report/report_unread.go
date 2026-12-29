package report

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
)

// OutsideConfiguration counts the files that the build constraints leave out.
type OutsideConfiguration struct {
	Files    int      `json:"files"`
	Examples []string `json:"examples,omitempty"`
}

// SkippedDirs counts the directories that were not read because of where they are.
type SkippedDirs struct {
	Total    int      `json:"total"`
	Examples []string `json:"examples,omitempty"`
}

// Unread counts the packages that were read and not built.
type Unread struct {
	// Packages is how many, Functions the functions (with a body) that they hold.
	Packages  int `json:"packages"`
	Functions int `json:"functions"`
	// Top lists the packages with the most functions (at most 10).
	Top []UnreadPackage `json:"top"`
	// SkippedLanguages are the languages of the directory that were not read at all (not a package that failed): why is
	// "declined" (asked, and no), "no-terminal" (could not ask, no -yes), "not-installed" (the extractor or the
	// toolchain is not there), "no-sandbox". Absent when every language was read.
	SkippedLanguages []SkippedLanguage `json:"skipped_languages,omitempty"`
	// ModulesNotIncluded are the Go modules under the directory that the patterns did not take in (a go.mod of their
	// own, not used by a go.work): no code of them was asked for. They do not make the result incomplete. Absent when
	// none.
	ModulesNotIncluded []ir.ModuleNotIncluded `json:"modules_not_included,omitempty"`
}

// SkippedLanguage is a language of the project that was not read, and why.
type SkippedLanguage struct {
	Lang string `json:"lang"`
	Why  string `json:"why"`
}

// UnreadPackage is one package that was read and not built.
type UnreadPackage struct {
	Package   string `json:"package"`
	Functions int    `json:"functions"`
	Why       string `json:"why"`
}

// UnreadOf counts the packages of errs that were read and not built (nil when there is none).
func UnreadOf(errs []ir.LoadError) *Unread {
	var u *Unread
	for _, e := range errs {
		if !e.Unread {
			continue
		}
		if u == nil {
			u = &Unread{Top: []UnreadPackage{}}
		}
		u.Packages++
		u.Functions += e.Functions
		u.Top = append(u.Top, UnreadPackage{Package: e.Package, Functions: e.Functions, Why: e.Message})
	}
	if u == nil {
		return nil
	}
	sort.SliceStable(u.Top, func(i, j int) bool {
		a, b := u.Top[i], u.Top[j]
		if a.Functions != b.Functions {
			return a.Functions > b.Functions
		}
		return a.Package < b.Package
	})
	if len(u.Top) > 10 {
		u.Top = u.Top[:10]
	}
	return u
}
