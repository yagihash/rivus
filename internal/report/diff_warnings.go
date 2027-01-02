package report

import (
	"fmt"
	"slices"
	"strings"
)

// diffWarnings says why a difference between old and cur may not come from the models: a result that did not finish,
// and what the two were made with, as far as a result records it (not the version of rivus, nor most flags).
func diffWarnings(old, cur *Report) []string {
	out := []string{}
	sides := []struct {
		name string
		r    *Report
	}{{"OLD", old}, {"NEW", cur}}
	for _, s := range sides {
		if incomplete, reasons := s.r.IncompleteState(); incomplete {
			out = append(out, fmt.Sprintf("the %s result is incomplete (%s): a finding that the other result has and this one does not may be missing because the analysis stopped, not because of a model", s.name, strings.Join(reasons, ", ")))
		}
	}
	for _, s := range sides {
		if s.r.Summary.Reanalysis != nil {
			out = append(out, fmt.Sprintf("the %s result left out bodies of dependency functions that a limit stopped (summary.reanalysis): findings may differ for that reason", s.name))
		}
		if s.r.Summary.LoadDependent {
			out = append(out, fmt.Sprintf("the %s result depends on the load of the machine (summary.load_dependent)", s.name))
		}
	}
	for _, c := range []struct {
		name string
		of   func(*Report) any
	}{
		{"schema_version", func(r *Report) any { return r.SchemaVersion }},
		{"target revision (the code may differ)", func(r *Report) any { return r.Target }},
		{"packages", func(r *Report) any { return r.Packages }},
		{"rule sets", func(r *Report) any { return r.Rules }},
		{"project model or rule files", func(r *Report) any { return ruleFileFacts(r.ProjectRules) }},
		{"model or rule files of -rules", func(r *Report) any { return ruleFileFacts(r.RuleFiles) }},
		{"access_path_depth (-k, -dep-k)", func(r *Report) any { return r.Summary.AccessPathDepth }},
		{"categories left out (-categories, -skip-categories)", func(r *Report) any {
			var names []string
			for _, c := range r.Summary.CategoriesExcluded {
				names = append(names, c.Category)
			}
			return names
		}},
		{"body_replaced_packages", func(r *Report) any {
			var names []string
			for _, p := range r.Summary.BodyReplacedPackages {
				names = append(names, p.Package+" from "+p.DeclaredIn)
			}
			return names
		}},
		{"body_replaced_types", func(r *Report) any {
			var names []string
			for _, t := range r.Summary.BodyReplacedTypes {
				names = append(names, t.Type+" from "+t.DeclaredIn)
			}
			return names
		}},
		{"body_replaced_ignored (-read-declared-bodies)", func(r *Report) any { return r.Summary.BodyReplacedIgnored }},
		{"dependencies_not_read (-own-packages-only)", func(r *Report) any { return r.Summary.DependenciesNotRead }},
		{"tests_skipped (-tests)", func(r *Report) any { return r.Stats.TestsSkipped }},
		{"outside_configuration (build constraints)", func(r *Report) any { return r.Summary.OutsideConfiguration }},
		{"skipped_dirs", func(r *Report) any { return r.Summary.SkippedDirs }},
		{"skipped_languages", func(r *Report) any {
			if r.Summary.Unread == nil {
				return nil
			}
			return r.Summary.Unread.SkippedLanguages
		}},
		{"modules_not_included (go.mod, go.work)", func(r *Report) any {
			if r.Summary.Unread == nil {
				return nil
			}
			var dirs []string
			for _, m := range r.Summary.Unread.ModulesNotIncluded {
				dirs = append(dirs, m.Dir)
			}
			return dirs
		}},
		{"functions_skipped", func(r *Report) any { return r.Summary.FunctionsSkipped }},
		{"dep_dirs (-dep-dir)", func(r *Report) any { return r.Summary.DepDirs }},
		{"packs", func(r *Report) any {
			if r.Summary.Packs == nil {
				return nil
			}
			return []any{r.Summary.Packs.Loaded, r.Summary.Packs.Excluded}
		}},
		{"extractor source", func(r *Report) any {
			var hashes []string
			for _, e := range r.Summary.Extractor {
				hashes = append(hashes, e.Lang+" "+e.SourceHash)
			}
			return hashes
		}},
	} {
		a, b := canonical(c.of(old), ""), canonical(c.of(cur), "")
		if a == b {
			continue
		}
		msg := "the results differ in " + c.name
		al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
		only := func(x, y []string) (out []string) {
			for _, v := range x {
				if v != "null" && v != "" && !slices.Contains(y, v) {
					out = append(out, v)
				}
			}
			return out
		}
		if o := only(al, bl); len(o) > 0 {
			msg += "; only OLD: " + strings.Join(o, ", ")
		}
		if n := only(bl, al); len(n) > 0 {
			msg += "; only NEW: " + strings.Join(n, ", ")
		}
		out = append(out, msg)
	}
	return out
}

// ruleFileFacts are the lines by which two results' model and rule files are compared: each file, and each thing it takes out.
func ruleFileFacts(summaries []RuleFileSummary) []string {
	var files []string
	for _, p := range summaries {
		files = append(files, p.File)
		for _, n := range p.CancelledRows {
			files = append(files, p.File+" cancels "+n.Language+" "+n.Name)
		}
		for _, id := range p.CancelledRules {
			files = append(files, p.File+" cancels rule "+id)
		}
		for _, n := range p.ReplacedRows {
			files = append(files, p.File+" replaces "+n.Language+" "+n.Name+" (drops: "+strings.Join(n.Dropped, "; ")+")")
		}
		for _, n := range p.ExtendedRows {
			files = append(files, fmt.Sprintf("%s extends %s %s (checks: %s; moves: %t)", p.File, n.Language, n.Name, strings.Join(n.Checks, "; "), n.Moves))
		}
		for _, c := range p.ExtendedRules {
			files = append(files, p.File+" adds check "+c.Check+" to rule "+c.Rule)
		}
		for _, n := range p.RemovedSources {
			files = append(files, p.File+" says no source of "+n.Language+" "+n.Name)
		}
	}
	return files
}
