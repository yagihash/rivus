// Package report builds, saves and queries the result of an analysis.
//
// The structured JSON is the primary output of rivus. Queries run
// on a Report, not on the program, so a saved report can answer questions
// without loading the source again.
package report

import (
	"fmt"
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/packs"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
	"github.com/yagihash/rivus/internal/vcs"
)

// SchemaVersion identifies the format of Report. It goes up when a reader of the format before can go wrong: a field is removed or renamed,
// its type or its meaning changes, or something that was written is not written any more. A field, or a value of a kind, that is only added
// does not raise it: a reader ignores the fields it does not know and takes a value it does not know as it is.
// TestResultSchemaVersionMatchesShape holds the shape; a change of meaning that leaves the shape alone is for its author to see.
// Other versions do not follow this: the graph file and the IR are refused unless theirs is the reader's own, and resolve reads rivus.sites
// and rivus.resolve without looking at it.
const SchemaVersion = "rivus.result/60"

// Report is the result of an analysis.
type Report struct {
	SchemaVersion string   `json:"schema_version"`
	Rules         []string `json:"rules"`
	// Target is the revision of the code that was analysed (absent outside a
	// git working tree).
	Target *vcs.Target `json:"target,omitempty"`
	// Packages lists the packages that were analysed, so that a site that
	// is missing can be told from a package that was not looked at.
	Packages      []string             `json:"packages"`
	Sites         []*sites.Site        `json:"sites,omitempty"`
	Findings      []*taint.Finding     `json:"findings"`
	Uncertainties []*taint.Uncertainty `json:"uncertainties"`
	// Suppressions are the places where a model removed taint (taint.Result.Suppressions): a result that a model of any origin does not let the data through to.
	Suppressions []*taint.Suppression `json:"suppressions,omitempty"`
	// AlreadyChecked are the flows that are not findings because their source says the value is checked from the start
	// (already_checked of a model file). Summary.AlreadyChecked counts them.
	AlreadyChecked []*taint.CheckedFlow `json:"already_checked,omitempty"`
	LoadErrors     []ir.LoadError       `json:"load_errors,omitempty"`
	// Expansions says what happened to the rules with match: implementations.
	Expansions []model.Expansion `json:"expansions,omitempty"`
	// ProjectRules are the rule files that the analysed directory brought (<dir>/.rivus/rules), with what
	// each of them can remove from the result: a sanitizer, a model that says that nothing flows. They are
	// read without a flag, and they are written by whoever wrote the code under analysis.
	ProjectRules []RuleFileSummary `json:"project_rules,omitempty"`
	// RuleFiles are the same of the rule files that -rules names.
	RuleFiles []RuleFileSummary `json:"rule_files,omitempty"`
	Stats     taint.Stats       `json:"stats"`
	Summary   Summary           `json:"summary"`
	// Heavy is what cost the most (only "models heavy").
	Heavy []*HeavyRow `json:"heavy,omitempty"`
	// FlowStopsMeasured says that the analysis marked the calls with no model that stop a flow (taint.Options.FlowStops);
	// a report read from a saved index has no marks. For Coverage; not part of the report.
	FlowStopsMeasured bool `json:"-"`
	// Costed is what the functions cost, when it was asked for (nil: not asked, or no analysis ran).
	Costed *Costed `json:"-"`
}

// RuleFileSummary counts what a rule file holds, and names what it takes out of what rivus ships, or may.
type RuleFileSummary struct {
	File        string `json:"file"`
	Sources     int    `json:"sources"`
	Sinks       int    `json:"sinks"`
	Sanitizers  int    `json:"sanitizers"`
	Propagators int    `json:"propagators"`
	// PureModels are the models that say that nothing flows through the function.
	PureModels int `json:"pure_models"`
	// DropAll are the sanitizers that remove every label ("*").
	DropAll int `json:"drop_all_sanitizers"`
	// Unscoped are the sanitizers without Neutralises: each hides the value from the sinks of every category.
	Unscoped int `json:"sanitizers_without_neutralises,omitempty"`
	// Removals are what the file takes out of what rivus ships, or may (model.Removals).
	model.Removals
	// OutrankedRows are the rows of the file with match: implementations that lost a fact at an implementation to the row
	// of that function itself (model.Rules.Outranked).
	OutrankedRows []model.OutrankedRow `json:"outranked_rows,omitempty"`
}

// ruleFileSummaries summarizes the rule files of one place (model.Rules.FileSets).
func ruleFileSummaries(rules *model.Rules, from model.SetFrom) []RuleFileSummary {
	var out []RuleFileSummary
	for _, rs := range rules.FileSets(from) {
		p := RuleFileSummary{File: rules.Written(rs.Origin), Sources: len(rs.Sources), Sinks: len(rs.Sinks), Sanitizers: len(rs.Sanitizers), Propagators: len(rs.Propagators), Removals: rs.Removals, OutrankedRows: rules.Outranked(rs)}
		for _, pr := range rs.Propagators {
			if pr.Pure {
				p.PureModels++
			}
		}
		for _, s := range rs.Sanitizers {
			if s.Neutralises == nil {
				p.Unscoped++
			}
			for _, d := range s.Drops {
				if d == "*" {
					p.DropAll++
					break
				}
			}
		}
		out = append(out, p)
	}
	return out
}

// AccessPathDepth is the depth at which the access paths are cut: in the functions of the project, and in those of the
// dependencies.
type AccessPathDepth struct {
	Project    int `json:"project"`
	Dependency int `json:"dependency"`
}

// Summary counts the uncertainties. It is the feedback loop of the closed list of kinds: the
// share of uncertainty attributable to rivus says where to invest, and the
// share of depth_limit is the number that should go down.
type Summary struct {
	// Untrusted says that the run was given -untrusted (absent otherwise).
	Untrusted bool `json:"untrusted,omitempty"`
	Findings  int  `json:"findings"`
	// Flows is the number of different flows among the findings (taint.Finding.Flow).
	Flows int `json:"flows"`
	// Incomplete is true when the analysis did not finish: the whole-run time limit was reached, the
	// summaries did not converge, a package was read and not built (a type error), or a Dart project has no package_config.json. The findings are then a part of what a complete run would give, and rivus ends with
	// the exit code of an incomplete analysis. IncompleteReasons says which ("timeout", "not_converged", "func_timeout", "budget", "unread_package:<package>:<kind>"; the stop of
	// -max-memory will add one). Both are always in the output.
	Incomplete        bool     `json:"incomplete"`
	IncompleteReasons []string `json:"incomplete_reasons"`
	// Program counts the uncertainties of the program, by kind and by
	// attributable_to.
	Program Counts `json:"program"`
	// OnFindings counts, by kind, the findings whose path has such an
	// uncertainty (a finding is counted once per kind).
	OnFindings map[string]int `json:"on_findings"`
	// RivusShare is the share of the program-level uncertainties
	// attributable to rivus, DepthLimitShare the share of depth_limit.
	RivusShare      float64 `json:"rivus_share"`
	DepthLimitShare float64 `json:"depth_limit_share"`
	// DispatchCandidates tells how many candidates the calls through
	// interfaces and function values have (0, 1, 2-5, 6-20, 21+). A call with
	// no candidate needs a model; many candidates call for a more precise
	// call graph.
	DispatchCandidates map[string]int `json:"dispatch_candidates"`
	// ValueCandidates tells how many functions were found for the value of the calls of function values (0, 1, 2-5, 6-20,
	// 21-32, 33+; the call sites of the code, once each, from the IR). 33+ is the calls that rivus leaves unresolved because more
	// than 32 functions flow to the value: their candidates are not followed. The same for every run.
	ValueCandidates map[string]int `json:"value_candidates"`
	// DispatchCandidatesApplied is how many candidates the analysis applied (the summary of the function, or the model), over
	// the calls through an interface, a trait or a function value: each (call, candidate) once, the ones that were not
	// applied not counted (the functions of a dependency of a call that has a model, a candidate with no body). It is the
	// cost that the analysis paid, not the candidates of the IR (those are dispatch_candidates).
	DispatchCandidatesApplied int `json:"dispatch_candidates_applied"`
	// DispatchNarrowed counts the calls through Fn::call (Rust) whose candidates were narrowed to the
	// closures that flow to the receiver: how many, and the candidates they had before and after (summed).
	// The numbers of DispatchCandidates are those after. Absent when none was narrowed.
	DispatchNarrowed *DispatchNarrowed `json:"dispatch_narrowed,omitempty"`
	// NumericStops is where taint was dropped because the value is a number or a bool (the default; -numeric-taint follows
	// them): how many times in total, in how many functions, and the functions with the most. A high count in a function means
	// text handled one character at a time (a rune or a byte read from a string) or many numeric conversions: look there when
	// a sink you expect is missing. Always present (0 when nothing was dropped). It counts the stops while the summaries are
	// built and applied too, in the function where each happens. Not the same as the numeric_stop notes (one per source).
	NumericStops NumericStops `json:"numeric_stops"`
	// ModelStops is, for each model that took a label off data that reached it (a sanitizer, a model that says nothing flows, a flow that
	// leaves an operand out), the number of calls, the labels and the source sites. A model of any origin is counted. The findings are not changed by it. Sorted by symbol. Absent when none.
	ModelStops []taint.ModelStop `json:"model_stops,omitempty"`
	// AlreadyChecked is, for each check of already_checked, the number of flows (one source and one sink) that are not
	// findings because the source says the value has the check. A flow that a function's check stops is not in it. Sorted
	// by label. Absent when none.
	AlreadyChecked []CheckedCount `json:"already_checked,omitempty"`
	// MemoryLimitBytes is the soft memory limit the run had (the Go runtime's, as GOMEMLIMIT); absent (0) when there was none.
	// MemoryLimitSource says where it came from: flag (-max-memory), env (GOMEMLIMIT), default (a quarter of the memory of the
	// machine) or none. MemoryLimitNote is why there was none, or that -max-memory overrode a GOMEMLIMIT. The limit changes how the
	// memory is used, not the result. Soft: below what the analysis holds live it is not kept.
	MemoryLimitBytes  int64  `json:"memory_limit_bytes,omitempty"`
	MemoryLimitSource string `json:"memory_limit_source,omitempty"`
	MemoryLimitNote   string `json:"memory_limit_note,omitempty"`
	// MemoryPeakBytes is the most memory the Go runtime counted in use during the run (total minus what it gave back: what the
	// soft limit looks at), read every 250 ms and at the end. MemoryLimitExceeded is whether it was more than 5% above the limit at any
	// time (peak > limit x 1.05: a soft limit that holds stays near the limit, a little under or over it); absent when there was no limit. true: the limit was lower than what the analysis holds live, it was not
	// kept, the collector ran on and the run took longer; raise it (-max-memory) and run again. The result is complete all the
	// same (not incomplete). GCCPUFraction is the share of the CPU time of the run that the collector used, in [0, 1], 3
	// decimals; always there (also without a limit). A guide to how hard the limit worked. They tell about this
	// run on this machine, not about the code.
	MemoryPeakBytes     int64    `json:"memory_peak_bytes,omitempty"`
	MemoryLimitExceeded *bool    `json:"memory_limit_exceeded,omitempty"`
	GCCPUFraction       *float64 `json:"gc_cpu_fraction,omitempty"`
	// LiveHeapMaxBytes is the largest amount that the collector marked live in the heap during the run
	// (/gc/heap/live:bytes, read with the peak). It counts what was allocated while it was marking, so in a phase that allocates
	// fast (the summary phase) it can be larger than what is really live; in the load phase it is close to it. Being below the
	// limit is not a necessary condition for keeping the limit (see memory_limit_exceeded, gc_cpu_fraction). Always there (also without a limit). Not the peak: with a soft limit the peak stays near the limit
	// whatever is live. About this run on this machine.
	LiveHeapMaxBytes int64 `json:"live_heap_max_bytes,omitempty"`
	// MemoryPhases is the peak memory in use during each phase of the run, in the order they ran (the same measure as
	// memory_peak_bytes, taken between the ends of the phases; a phase shorter than the 250 ms sample is seen at its ends only).
	// About this run on this machine: not part of what the analysis finds.
	MemoryPhases []MemoryPhase `json:"memory_phases,omitempty"`
	// TopSymbols lists the symbols behind the uncertainties rivus can
	// reduce itself: library calls without a model, and interface methods
	// without a known implementation. They show where a model helps most.
	TopSymbols map[string][]SymbolCount `json:"top_symbols"`
	// OnFindingsTop is, with -pass-stats, where the notes that the findings carry are: for each kind of note, the 10
	// symbols with the most notes (Notes), and in how many findings (Findings). The notes of a finding are on its path, so
	// a call that many paths go through is counted for each of them; this says which calls those are. OnFindingsCandidates
	// is, of the notes of calls through an interface or a function value (dynamic_dispatch), how many have 0, 1, 2-5,
	// 6-20, 21+ candidates. Both are absent without -pass-stats.
	OnFindingsTop        map[string][]NoteSymbol `json:"on_findings_top,omitempty"`
	OnFindingsCandidates map[string]int          `json:"on_findings_dispatch_candidates,omitempty"`
	// LoadDependent is true when the result depends on the load of the machine: a time limit
	// (-func-timeout, -timeout) stopped the analysis of a function or of the run, or -stop-memory stopped the run, and what a
	// clock or the memory cuts is not the same twice. LoadDependentNote says it, with the numbers (stats has them).
	LoadDependent     bool   `json:"load_dependent,omitempty"`
	LoadDependentNote string `json:"load_dependent_note,omitempty"`
	// Unread is what was read and not built: the packages with a type error, and those that import
	// them (go/ssa builds nothing for them). Absent when every package was built. They stay in
	// packages; the functions they hold are not in the analysis, and no finding can come from them.
	Unread *Unread `json:"unread,omitempty"`
	// SkippedDirs are the directories of the project that an extractor did not read because of where they are (Dart: a
	// hidden directory, and `build` at the top): code in them is not in the analysis, and may be shipped. Not tests
	// (stats.tests_skipped is the tests). Absent when none.
	SkippedDirs *SkippedDirs `json:"skipped_dirs,omitempty"`
	// ClosedWorld says that the Dart extractor made calls direct on the assumption that the code that was read holds every
	// override of a member of a class of the project, and what it did not read. Absent when no call was made so.
	ClosedWorld *ClosedWorld `json:"closed_world,omitempty"`
	// DependenciesNotRead are the dependencies that the code reaches and that were not read because
	// -own-packages-only leaves them out: the names that -read-dep takes to read them.
	DependenciesNotRead []string `json:"dependencies_not_read,omitempty"`
	// OutsideConfiguration are the files of the project that the build constraints leave out of the configuration this
	// run stands for (Go: `//go:build ignore`, `_windows.go` on another system): code that is not in the analysis, and is
	// not a test. The answer is about this configuration (a range declaration; nothing else changes). Absent when none.
	OutsideConfiguration *OutsideConfiguration `json:"outside_configuration,omitempty"`
	// Isolation says how a Rust project was read: reading it runs the build scripts and the macros of the project. Absent when no Rust
	// project was read (Go and Dart are not built).
	Isolation *Isolation `json:"isolation,omitempty"`
	// Extractor says which source each extractor that ran was built from, and whether that is the source this rivus was built with:
	// one entry for each of Dart and Rust, in the order they were read. A run from -ir has one entry, with Match "n/a(-ir)". Absent for Go only.
	Extractor []ExtractorCheck `json:"extractor,omitempty"`
	// GoVersion says whether the Go modules that were read are written for a newer Go than this rivus was verified with. Absent
	// when no Go module was read. It never stops the run.
	GoVersion *GoVersion `json:"go_version,omitempty"`
	// DartVersion says whether the Dart package that was read needs a newer Dart than this rivus was verified with (the sdk constraint of
	// its pubspec.yaml). Absent when no Dart package was read. It never stops the run.
	DartVersion *DartVersion `json:"dart_version,omitempty"`
	// BodyReplacedPackages are the packages whose body was not read because a model declares that it stands for it
	// (bodies of a model file, or -body-replaced; the code of the project only by an OwnCode declaration): a call of
	// their functions is the model
	// when it has a row for the function, and unmodeled_library_call when it has none; code inside them is not
	// analysed. Sorted by package. Absent when none was left out.
	BodyReplacedPackages []BodyReplacedPackage `json:"body_replaced_packages,omitempty"`
	// BodyReplacedTypes are the types whose methods were left out (types in bodies.replaced_by_rows of a model file), sorted by type.
	// Absent when none was.
	BodyReplacedTypes []BodyReplacedType `json:"body_replaced_types,omitempty"`
	// BodyReplacedUnmatched are the declarations of the user (a rule file or -body-replaced) that named no function of
	// this program: a mistyped name, or code of the project that no OwnCode declaration names. Absent when there is none.
	BodyReplacedUnmatched []UnmatchedDeclaration `json:"body_replaced_unmatched,omitempty"`
	// ReplacedBodies is absent when no model file has a row that stands for bodies (bodies.replaced_by_rows) and no declaration
	// of OwnCode left out code of the project.
	ReplacedBodies *ReplacedBodies `json:"replaced_bodies,omitempty"`
	// AccessPathDepth is the access path depth of the project and of the dependencies (-k and -dep-k), always: a flow
	// that goes through a path that was cut at this depth carries access_path_truncated.
	AccessPathDepth *AccessPathDepth `json:"access_path_depth,omitempty"`
	// FunctionsSkipped are the functions whose body the extractor could not read (the compiler's interface stopped on it: Rust,
	// an async closure), counted by crate; the functions are not in the analysis, and a call of one is a note
	// (dependency_body_unread, project_body_unread). Project is how many are code of the project: a flow through them is not
	// seen. Absent when none was skipped.
	FunctionsSkipped *FunctionsSkipped `json:"functions_skipped,omitempty"`
	// FunctionsCut are the functions that a limit stopped (the work limit, -func-timeout, -timeout): which, in which package, and for
	// a function of a dependency how to keep it from being read (-body-replaced). Absent when none was stopped.
	FunctionsCut *FunctionsCut `json:"functions_cut,omitempty"`
	// FunctionsUnfinished are the functions that were still to be analysed when -timeout or -stop-memory stopped the analysis.
	// Absent otherwise, and when the run was stopped before the analysis (no function is known then).
	FunctionsUnfinished *FunctionsUnfinished `json:"functions_unfinished,omitempty"`
	// Reanalysis says that the code was analysed again without the bodies of the dependency functions that a limit stopped
	// (see Reanalysis). Absent when the code was analysed once.
	Reanalysis *Reanalysis `json:"reanalysis,omitempty"`
	// Coarse says that the result was made with coarse settings (only "models heavy").
	Coarse *Coarse `json:"coarse,omitempty"`
	// UnverifiedVersions are the modules that a model has a `checked` record for, and that the program uses at a
	// version outside the records' ranges: the rows were applied to a version that was not checked (the rows are applied all
	// the same). One entry for each module, sorted by package. Absent when there is none, and for a module that has no record.
	// The version is the one go.mod (Go), pubspec.lock (Dart: hosted packages) or Cargo.lock (Rust: registry crates) says; a
	// project that was read without its directory (-ir) has none. A lock file with several versions of a package lists the
	// package once (all_used).
	UnverifiedVersions []model.UnverifiedVersion `json:"unverified_versions,omitempty"`
	// CategoriesExcluded are the categories whose findings were left out of the output by -categories or -skip-categories, with how
	// many findings each had (sorted by category). Findings is the count of the findings of this run, and the findings of these
	// categories are not in it. Absent when no finding was left out (and by default).
	CategoriesExcluded []CategoryExcluded `json:"categories_excluded,omitempty"`
	// BodyReplacedIgnored is how many declarations -read-declared-bodies left out: the bodies were read. Absent when 0.
	BodyReplacedIgnored int `json:"body_replaced_ignored,omitempty"`
	// DepDirs are the directories that -dep-dir named: the Go packages under them were read as dependencies. Absent when none.
	DepDirs []string `json:"dep_dirs,omitempty"`
	// DependencySites says that the sources and the sinks were listed in the functions of the project only, not in those of the
	// dependencies: a flow from the input of the user to a dangerous call inside a library is not found unless a
	// sink model says so at the call of the library's API. Present when the run read the body of any dependency function.
	DependencySites *DependencySites `json:"dependency_sites,omitempty"`
	// CallbackParamUnresolved are the calls that a callback_param source names and whose function (the handler) was not found where
	// the call is made: the parameters of that function are not treated as sources, with or without a finding. Where the call is made,
	// not where the source would have been (which function that is, is not known). Sorted by place. Absent when none.
	CallbackParamUnresolved *UnresolvedSites `json:"callback_param_unresolved,omitempty"`
	// SinksSuppressedByCondition counts the sinks that a condition of a rule took away from a call (the Content-Type of the
	// response is a constant that a browser does not run as HTML, and the like): such a call is in no finding and no
	// uncertainty, so this is where it shows. By language, category and condition (header_set, arg_value, arg_entry, fixed_url_host).
	// Absent when none.
	SinksSuppressedByCondition []sites.Suppressed `json:"sinks_suppressed_by_condition,omitempty"`
	// UnmatchedRules are the source, sink, sanitizer and propagator rules of the rule files that the user gave (-rules, the rules of the project) that
	// met nothing in the program: no function, call, type or field of it has the name they write. The rule finds nothing, and the result does not
	// otherwise say so. So are the `moves: none` rows that take no flow of a body away (UnmatchedRule.BodyRead) (the built-in rules are not listed). Sorted by file, role and name. Absent when none.
	UnmatchedRules []UnmatchedRule `json:"unmatched_rules,omitempty"`
	// SignatureChecks are the model entries with a `signature` that was not found to be the function's.
	SignatureChecks []SignatureCheck `json:"signature_checks,omitempty"`
	// Packs says which packs of rivus (the models of single libraries, loaded when the program uses the library) the run loaded, at
	// which versions of their libraries, whether a version is outside the range the rows were checked against, which ones were left out
	// (-rules-exclude), and which manifests could not be read. Absent when there is nothing to say.
	Packs *packs.Summary `json:"packs,omitempty"`
}

// UnmatchedRule is a rule that met nothing in the program, or whose `moves: none` met a body that is read (Summary.UnmatchedRules): the role (source, sink, sanitizer, propagator, or config_read for a `reads_config` entry), the kind of a
// source, the symbol (a field source: the field) or (a param_type source) the type it names, and the rule file.
type UnmatchedRule struct {
	Role   string `json:"role"`
	Kind   string `json:"kind,omitempty"`
	Symbol string `json:"symbol,omitempty"`
	Type   string `json:"type,omitempty"`
	File   string `json:"file"`
	// OnlyInReplacedBodies says that the name is met in bodies of the project that were left out (ReplacedBodies) and nowhere
	// else: the rule has no effect because of that, not because of how it is written.
	OnlyInReplacedBodies bool `json:"only_in_replaced_bodies,omitempty"`
	// At are the arguments (`arg5`, `named.x`) that the row names and that no declaration and no call of the function has.
	// The row met the function: only these places are not met.
	At []string `json:"at,omitempty"`
	// BodyRead says that the row met a function of the project whose body is read, and that its `moves: none` does not take
	// the flows of the body away in a direct call. What else the row says is in effect.
	BodyRead bool `json:"body_read,omitempty"`
	// AlreadyChecked is the check of an item of already_checked that was put on no value, and Line where the item is
	// written in File.
	AlreadyChecked string `json:"already_checked,omitempty"`
	Line           int    `json:"line,omitempty"`
	// NoSource says that the row met a function and that its `value_from: none` took no source away: no row makes a source
	// of what a call of the function gives or of one of its arguments. What comes from the receiver is not taken away.
	NoSource bool `json:"no_source,omitempty"`
	// EmptySet says that the row stands for a set of functions and that the program has none of them.
	EmptySet EmptySet `json:"-"`
	// WithoutTypeArgs is the name of a row that writes type arguments, without them, where the program has that one and not
	// the written one; stderr says to write it so.
	WithoutTypeArgs string `json:"-"`
}

// EmptySet is whether what a rule row stands for is a set of functions with nothing in it, and who says it on stderr.
type EmptySet int

const (
	// NotEmptySet: the row names one thing, or its set has a function (also one that was too large to be expanded).
	NotEmptySet EmptySet = iota
	// NoneFits: no function of the program fits.
	NoneFits
	// NotExpanded: the set could not be made, which is said where the rules are fitted (model.Expansion.Note).
	NotExpanded
)

// BodyReplacedType is a type whose methods were left out, and why.
type BodyReplacedType struct {
	Type       string `json:"type"`
	DeclaredIn string `json:"declared_in"`
	// Pack is the pack that declares it, "" when no pack does: what summary.packs counts by.
	Pack   string `json:"-"`
	Reason string `json:"reason"`
	// OwnCode says that the declaration takes the code of the project too.
	OwnCode bool `json:"own_code,omitempty"`
	// Functions is how many functions (the closures made in the methods included) were left out of the program.
	Functions int `json:"functions"`
}

// UnmatchedDeclaration is a declaration that named no function of the program. One of Package and Type is set.
type UnmatchedDeclaration struct {
	Package    string `json:"package,omitempty"`
	Type       string `json:"type,omitempty"`
	DeclaredIn string `json:"declared_in"`
}

// BodyReplacedPackage is a package whose body was not read, and why.
type BodyReplacedPackage struct {
	// Package is the declaration as it was written (it may end in /...: the package and what is under it).
	Package string `json:"package"`
	// DeclaredIn is the rule set that declares it: its file, "builtin:..." or "-body-replaced".
	DeclaredIn string `json:"declared_in"`
	// Pack is the pack that declares it, "" when no pack does: what summary.packs counts by.
	Pack   string `json:"-"`
	Reason string `json:"reason"`
	// OwnCode says that the declaration takes the code of the project too.
	OwnCode bool `json:"own_code,omitempty"`
	// Functions is how many functions were read and then left out of the program (the core drops them after the extractor
	// read the package). Not there when the extractor did not read the package.
	Functions int `json:"functions,omitempty"`
	// FunctionsDeclared is how many functions the package declares, for a package that the extractor was told not to
	// read: nothing was read, so nothing was left out (Functions). Not there when the extractor read the package.
	FunctionsDeclared int `json:"functions_declared,omitempty"`
}

// DependencySites is where the sites were not looked for.
type DependencySites struct {
	// Searched is always false: the functions of the dependencies were read to follow the flow, not to find sites in them.
	Searched bool `json:"searched"`
	// DependencyFunctions is how many functions of dependencies were read.
	DependencyFunctions int `json:"dependency_functions"`
}

// Isolation is how the code of a project was run to read it.
type Isolation struct {
	// Mode is "sandbox" (under the sandbox of the system, Seatbelt or Landlock and seccomp: no network while it was built, no files but the project's and the work directory)
	// or "host" (-unsafe-host-exec: the build scripts and the macros ran on this machine, with the rights of the user, without isolation).
	Mode   string `json:"mode"`
	Detail string `json:"detail"`
	// DeveloperDir is the DEVELOPER_DIR that the build got under the sandbox (macOS); absent when none was set.
	DeveloperDir *DeveloperDir `json:"developer_dir,omitempty"`
}

// ExtractorCheck is the answer of an extractor to "which source were you built from?", read once before the analysis, and the comparison with the
// value this rivus was built with. It never stops the run: a different source gives a result that may differ, and is recorded.
type ExtractorCheck struct {
	// Lang is "rust" or "dart"; absent in the entry of -ir (a stored stream has no extractor to ask).
	Lang string `json:"lang,omitempty"`
	// Path is the extractor that was asked (absolute).
	Path string `json:"path,omitempty"`
	// Schema is the version of the IR that the extractor says it writes.
	Schema string `json:"schema,omitempty"`
	// SourceHash is the hash of the source the extractor was built from ("unknown": it was built without it, or it did not answer).
	SourceHash string `json:"source_hash,omitempty"`
	// ExpectedHash is the hash of the source of the extractor that this rivus was built with ("unknown": a plain go build).
	ExpectedHash string `json:"expected_hash,omitempty"`
	// Match is "yes" (both known and equal), "no" (both known and different: build the extractor again), "unknown_binary" (this rivus was built
	// without its hash: build rivus with make build), "unknown_extractor" (the extractor did not say: an old one, a failed or timed out call, or
	// built without the hash: build it again), "unchecked" (it was not asked: no isolation to run it in), or "n/a(-ir)".
	Match string `json:"match"`
	// Detail says why for every Match but "yes".
	Detail string `json:"detail,omitempty"`
}

// DeveloperDir is the developer directory of the build: Source is "user" (-isolation-env) or "default" (the Command Line Tools,
// because the sandbox cannot read Xcode.app).
type DeveloperDir struct {
	Value  string `json:"value"`
	Source string `json:"source"`
}

// Build assembles a report.
func Build(packages []string, loadErrors []ir.LoadError, st *sites.Result, res *taint.Result, rules *model.Rules) *Report {
	r := &Report{
		SchemaVersion: SchemaVersion,
		Sites:         st.Sites,
		Findings:      res.Findings,
		Uncertainties: res.Uncertainties,
		Suppressions:  res.Suppressions,

		AlreadyChecked: res.CheckedFlows,
		LoadErrors:     loadErrors,
		Stats:          res.Stats,
		Expansions:     rules.Expansions,
		ProjectRules:   ruleFileSummaries(rules, model.FromProject),
		RuleFiles:      ruleFileSummaries(rules, model.FromUser),
	}
	// A rule that was not expanded because it had too many implementations
	// leaves flows through those implementations unseen: say so.
	for _, e := range rules.Expansions {
		if e.Missing {
			r.Uncertainties = append(r.Uncertainties, taint.NewUncertainty(taint.KindMissingSource, "generated_code_missing: "+e.Note, e.Symbol))
		}
		if e.Limited {
			r.Uncertainties = append(r.Uncertainties, taint.NewUncertainty(taint.KindDynamicDispatch,
				fmt.Sprintf("expansion_limit: %d implementations exceed the limit of %d; the rule applies to the interface method only", e.Count, e.Max), e.Symbol))
		}
	}
	r.Packages = append(r.Packages, packages...)
	sort.Strings(r.Packages)
	for _, rs := range rules.Sets {
		name := rs.Name
		if name == "" {
			name = rs.Origin
		}
		name = rules.Written(name)
		if rs.SourcesSinksLeftOut {
			name += " (sources and sinks left out)"
		}
		r.Rules = append(r.Rules, name)
	}
	// The arrays of the output are arrays when they are empty, so that a reader
	// does not have to take null for one.
	if r.Findings == nil {
		r.Findings = []*taint.Finding{}
	}
	if r.Uncertainties == nil {
		r.Uncertainties = []*taint.Uncertainty{}
	}
	if r.Packages == nil {
		r.Packages = []string{}
	}
	if r.Rules == nil {
		r.Rules = []string{}
	}
	r.Summary = summarize(r)
	r.Summary.IncompleteReasons = append(IncompleteReasons(&r.Stats), UnreadReasons(r.LoadErrors)...)
	r.Summary.Incomplete = len(r.Summary.IncompleteReasons) > 0
	r.Summary.CallbackParamUnresolved = unresolvedSites(r.Uncertainties, sites.CallbackUnresolvedPrefix)
	r.Summary.NumericStops = numericStopsOf(res.NumericStops)
	r.Summary.ModelStops = res.ModelStops
	r.Summary.AlreadyChecked = checkedCounts(res.CheckedFlows)
	r.Summary.ValueCandidates = res.ValueCandidates
	if r.Summary.ValueCandidates == nil {
		r.Summary.ValueCandidates = map[string]int{}
	}
	r.Summary.DispatchCandidatesApplied = res.DispatchApplied
	r.Summary.SinksSuppressedByCondition = st.SuppressedByCondition
	if st.DependencyFunctions > 0 {
		r.Summary.DependencySites = &DependencySites{DependencyFunctions: st.DependencyFunctions}
	}
	return r
}

// The reasons of summary.incomplete_reasons.
const (
	ReasonTimeout       = "timeout"        // the time limit of the whole run (-timeout) was reached
	ReasonMemory        = "memory"         // the memory of the process neared -stop-memory: the run stopped there, and what was not analysed yet is missing
	ReasonNotConverged  = "not_converged"  // the summaries still changed after the last pass (-max-passes)
	ReasonFuncTimeout   = "func_timeout"   // a function was stopped by its own time limit (-func-timeout): its summary may miss flows
	ReasonBudget        = "budget"         // a function was stopped by the work limit (the budget): its summary may miss flows
	ReasonUnreadPackage = "unread_package" // a package (unit) was read and not built (a type error, a failed read): what it holds is not in the result
	ReasonUnknown       = "unknown"        // an index of an older form that holds neither summary.incomplete nor stats: not known
)

// The values of GoVersion.Match.
const (
	GoYes     = "yes"     // no module that was read says a go line newer than the verified one
	GoNewer   = "newer"   // a module says a newer go line: the language may have what this rivus was not checked against
	GoUnknown = "unknown" // no module has a go line that can be read (an old go.mod, or no go.mod): nothing to compare
)

// The values of DartVersion.Match.
const (
	DartYes     = "yes"     // the lowest SDK that the constraint allows is not newer than the verified one
	DartNewer   = "newer"   // it is newer: the language may have what this rivus was not checked against
	DartUnknown = "unknown" // no pubspec.yaml, no sdk constraint, or one without a lower bound: nothing to compare
)

// MemoryPhase is the most memory in use during one phase of the run (Summary.MemoryPhases).
type MemoryPhase struct {
	Phase     string `json:"phase"`
	PeakBytes int64  `json:"peak_bytes"`
}
