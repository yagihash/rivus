// Package sites enumerates the places where a rule matches: source sites,
// where untrusted data enters, and sink sites, where it must not arrive.
//
// Enumeration is level L0 (rule matching on resolved symbols) plus the L1
// literal mark. It needs neither a call graph nor any data flow analysis, so
// it is fast. Every site has a stable ID and a fingerprint.
package sites

import (
	"slices"
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// Roles of a site.
const (
	RoleSource = "source"
	RoleSink   = "sink"
)

// Roles are the roles of a site: the one list that the check of "rivus sites -role", its help and the completion read.
var Roles = []string{RoleSource, RoleSink}

// KindFieldWrite is the kind of a sink site that is an assignment to a field (fieldwrite.go).
const KindFieldWrite = "field_write"

// Site is one place where a rule matches.
type Site struct {
	ID       string `json:"id"`
	Role     string `json:"role"`
	Kind     string `json:"kind"` // call_result, param_type, field, call, field_write, func_exit
	Func     string `json:"func"`
	Symbol   string `json:"symbol"`
	Category string `json:"category,omitempty"`
	// Categories are all the categories of the sink rows that read the same positions (a built-in row and a project
	// row of another category for the symbol), the first being Category. Only when there are two or more.
	Categories  []string          `json:"categories,omitempty"`
	Labels      []string          `json:"labels,omitempty"` // source labels, or the labels a sink accepts
	Position    ir.Position       `json:"position"`
	Snippet     string            `json:"snippet"`
	LiteralOnly *bool             `json:"literal_only,omitempty"` // L1, sinks only
	Fingerprint map[string]string `json:"fingerprint"`
	// NoteOnly is Undecided, as the output says it: data that reaches this sink gives a note, not a finding, unless a
	// caller gives the function a value of the type.
	NoteOnly bool `json:"note_only,omitempty"`

	// IR is where the site is in the neutral IR.
	IR *IRRef `json:"-"`

	// Callee is the function a site on a call of a function value is for (the
	// call may reach several, and each is a site of its own).
	Callee string `json:"-"`

	// Given is set for a sink site that a call makes of a function that it is given and calls (the function named as a
	// value, which the rules declare a sink: the call is where the site is, Callee is the function). Each entry is one
	// way that the call fills the parameters of the function: for each parameter, the place among the operands of the
	// call of what fills it (-1: nothing). A row of calls has one way; a function that is not read has one for each
	// operand that it may be called with.
	Given [][]int `json:"-"`

	// ExitParams is, for a sink site at a return (KindExit), the parameters of the function that the field's function type
	// has, by their position there (argN of the rules is Params[ExitParams[N]]).
	ExitParams []int `json:"-"`

	// RetTo is, for a source site that has Given, the place that the call puts what the function returns in (the selector
	// of the `ret` of the row: result0, an operand).
	RetTo string `json:"-"`

	// Inside is set for the site that stands, at a call of the project, for a sink inside the dependency that the call
	// goes into: the sink itself (depsinks.go). Public is the ID that the output gives the site, when it is not ID.
	Inside *Site  `json:"-"`
	Public string `json:"-"`

	// RowWrite is set for the site that stands for a write of a row of a model to a value that may be one that sinks
	// ask for (rowwrite.go): it gives a note, never a finding.
	RowWrite bool `json:"-"`

	Sink  []model.Sink   `json:"-"`
	Src   []model.Source `json:"-"`
	irpos ir.Pos
	order int
}

// Undecided says that the site is a sink only if a value made elsewhere is of the type that its rows ask for: the data
// that reaches it gives a note, not a finding.
func (s *Site) Undecided() bool {
	for i := range s.Sink {
		if !s.Sink[i].UndecidedArg {
			return false
		}
	}
	return len(s.Sink) > 0
}

// CallerMustSetHeader says that the site is a sink only through a caller that set the header that its rows ask for
// (`only_when`): without one there is no finding and no note.
func (s *Site) CallerMustSetHeader() bool {
	for i := range s.Sink {
		if !s.Sink[i].CallerMustSetHeader {
			return false
		}
	}
	return len(s.Sink) > 0
}

// Pos is the place of the site in the IR (the position of the call, or of the parameter).
func (s *Site) Pos() ir.Pos { return s.irpos }

// Result is the enumeration of a program.
type Result struct {
	Sites []*Site
	// ByIRInstr maps an instruction of the IR to the sites it carries, and
	// ByIRParam a parameter.
	ByIRInstr map[IRInstr][]*Site
	ByIRParam map[IRParam][]*Site
	// ProjectRoot is where the project is, to name its files without it (the fingerprints are made so).
	ProjectRoot ir.ProjectRoot
	// ByID finds a site by ID.
	ByID map[string]*Site
	// callbackFormReads and callbackFormBuilds count the forms of the callers of a helper that callbackTargets asked for and made (a test
	// reads them: a function is made once).
	callbackFormReads, callbackFormBuilds int
	// UnresolvedCallbacks are the calls of a symbol that a callback_param source names, whose function operand was
	// not found: the text of the note the analysis makes there (unresolved_callee).
	UnresolvedCallbacks map[IRInstr]string
	// UnresolvedExits are the assignments to a field with a sink at a return whose function was not found: the text of the
	// note the analysis makes there (unresolved_callee).
	UnresolvedExits map[IRInstr]string
	// FixedURLs are the calls in the functions of the project that make a URL whose host is fixed (fixedurl.go).
	FixedURLs map[IRInstr]FixedURL
	// DependencyFunctions is the number of functions of dependencies in the program. Sites are listed only in the
	// functions of the project, so none is searched for in these.
	DependencyFunctions int
	// SuppressedByCondition counts the sinks that a `not_when` of a rule (Sink.Unless) and the constant beginning of a URL (fixedhost.go) took away from a call: they are in no finding and no uncertainty, so this is where they show.
	// A call and a category are counted once per condition, however many symbols name the same call. Sorted.
	SuppressedByCondition []Suppressed
	// safeByCondition holds, for the calls of the project, the sinks that a condition of the call's own row took away
	// (SafeByCondition).
	safeByCondition map[safeAt][]takenSink
	// Canon are the type aliases of the program.
	Canon ir.TypeCanon
	// Fields are the field rules by the type behind its aliases: the ones that the sites of field reads are made of.
	Fields map[string][]model.Source
	// headerKept are, for each header condition, the operands of calls that are given a response that it holds for
	// (writerwrap.go).
	headerKept []headerKept
}

// Suppressed is how many sinks of one category a kind of condition took away, in the code of one language.
type Suppressed struct {
	Lang     string `json:"lang"`
	Category string `json:"category"`
	// Reason is the condition: header_set, arg_value, arg_entry or fixed_url_host.
	Reason string `json:"reason"`
	Count  int    `json:"count"`
}

// SinkArgs returns the dangerous argument positions of a call with n
// arguments, according to the sink rules (all arguments when none is given).
func SinkArgs(sinks []model.Sink, n int) []int {
	seen := map[int]bool{}
	var out []int
	for i := range sinks {
		for _, a := range sinks[i].WholeArgs(n) {
			if !seen[a] {
				seen[a] = true
				out = append(out, a)
			}
		}
	}
	sort.Ints(out)
	return out
}

// sinkOperands are the arguments of a call with n arguments that the sinks read something of: SinkArgs, and the slice
// of the variadic arguments where a sink names elements of it (the last argument). It is for the question whether
// everything a sink reads is a constant.
func sinkOperands(sinks []model.Sink, n int) []int {
	out := SinkArgs(sinks, n)
	for i := range sinks {
		if len(sinks[i].Varargs.Index) > 0 && n > 0 && !slices.Contains(out, n-1) {
			return append(out, n-1)
		}
	}
	return out
}

// SinkPartsAt are the parts of the sinks of a call: the position and the field below it that is dangerous. Arg of a part
// that is returned is the place among the operands of the call (each row counts from its own arg0, Arg0). A position that
// a sink takes whole is not among them (whole says more); a position out of the arguments is not either.
func SinkPartsAt(sinks []model.Sink, c CallShape) []model.SinkPart {
	whole := map[int]bool{}
	for _, a := range SinkArgOperands(sinks, c) {
		whole[a] = true
	}
	wholeRecv := false
	for i := range sinks {
		wholeRecv = wholeRecv || sinks[i].WholeRecv()
	}
	var out []model.SinkPart
	for i := range sinks {
		first := c.arg0(sinks[i].SelfFirst)
		for _, p := range sinks[i].PartList() {
			switch {
			case p.Recv:
				if wholeRecv {
					continue
				}
			case p.Arg != nil:
				at := first + *p.Arg
				if at >= c.N || whole[at] {
					continue
				}
				p.Arg = &at
			}
			out = append(out, p)
		}
	}
	return out
}

// AllCategories are the categories of the site: Categories, or Category alone. nil for a site that has none.
func (s *Site) AllCategories() []string {
	switch {
	case len(s.Categories) > 0:
		return s.Categories
	case s.Category != "":
		return []string{s.Category}
	}
	return nil
}

// categoriesOf are the distinct categories of the sinks in order, or nil when there is one.
func categoriesOf(sinks []model.Sink) []string {
	var out []string
next:
	for _, s := range sinks {
		for _, c := range out {
			if c == s.Category {
				continue next
			}
		}
		out = append(out, s.Category)
	}
	if len(out) < 2 {
		return nil
	}
	return out
}

func labelsOf(srcs []model.Source) []string {
	set := map[string]bool{}
	for _, s := range srcs {
		for _, l := range s.Labels {
			set[l] = true
		}
	}
	return sortedKeys(set)
}

// acceptsOf merges the labels the sink rules react to. A rule without a
// label list reacts to every label, so the merged answer is "any" (nil).
func acceptsOf(sinks []model.Sink) []string {
	set := map[string]bool{}
	for _, s := range sinks {
		if len(s.Accepts) == 0 {
			return nil
		}
		for _, l := range s.Accepts {
			set[l] = true
		}
	}
	return sortedKeys(set)
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
