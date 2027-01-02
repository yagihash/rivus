// Package ir defines the neutral intermediate representation that every
// extractor produces and the core analyses (ARCHITECTURE 2).
//
// A function is a control flow graph of basic blocks. Values live in named
// local variables that may be assigned more than once: there are no φ
// functions, the core builds the SSA form (internal/ssabuild). Exceptions,
// async calls, defer and go are edges and flags, not instructions.
//
// The IR carries positions, not text: snippets are cut from the source by the
// core. It does carry the full content of constants.
package ir

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// SchemaVersion identifies the format of the stream. It goes up for every change of its shape, an added field too (an older extractor does not
// write the new field, and the reader refuses it); TestIRSchemaVersionMatchesShape fails when the shape changes and this does not.
const SchemaVersion = "rivus.ir/18"

type (
	// FuncID is the fully qualified name of a function.
	FuncID string
	// TypeID names a type; two values have the same type iff the IDs are equal.
	TypeID string
	// LocalID numbers a local variable in a function.
	LocalID int
	// BlockID numbers a block in a function.
	BlockID int
)

// NoLocal is the absence of a local, where one is optional.
const NoLocal LocalID = -1

// Pos is a range in a source file.
type Pos struct {
	File   string `json:"file,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Length int    `json:"length,omitempty"`
	// Line and Col (1-based) are for the reader of the stream; the offset is
	// what identifies the place.
	Line int `json:"line,omitempty"`
	Col  int `json:"col,omitempty"`
	// Directive is the place that a //line directive gives, set when it is not where the code is.
	Directive DirectivePos `json:"directive,omitzero"`
	// OrderName is the name by which the position is ordered where that is neither Directive.File nor File: the name
	// that the directives of a file that cgo generated give, which is resolved against the directory of that file.
	OrderName string `json:"order_name,omitempty"`
}

// DirectivePos is the place that a //line directive gives to code (in the grammar file of a generator, say). It is
// not where the code is: the file is a name that the analysed code wrote, which is shown and never opened.
type DirectivePos struct {
	File string `json:"file"`
	Line int    `json:"line"`
	// Column is 0 when the directive gives none.
	Column int `json:"column,omitempty"`
}

// OrderFile is the name of the file by which positions are ordered, and so the sites of a function are numbered: the
// name that a //line directive gives, when there is one.
func (p Pos) OrderFile() string { return cmp.Or(p.OrderName, p.Directive.File, p.File) }

// IsZero reports whether the position is unknown.
func (p Pos) IsZero() bool { return p == Pos{} }

// Position is a position as the output shows it.
type Position struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Offset int    `json:"offset"`
	// Directive is set when a //line directive gives the code another place than this one.
	Directive DirectivePos `json:"directive_position,omitzero"`
}

func (p Position) String() string { return fmt.Sprintf("%s:%d", p.File, p.Line) }

// Position converts a position of the IR to the one the output shows.
func (p Pos) Position() Position {
	return Position{File: p.File, Line: p.Line, Column: p.Col, Offset: p.Offset, Directive: p.Directive}
}

// SyntaxErrorPrefix starts the message of the load error that an extractor writes for a file that was read on a tree
// that the parser recovered (a syntax error), with the file as the package and unread set. The core takes such a file
// as one whose findings are not clear (taint.Engine.recoveredFiles). The Dart extractor writes it
// (extractor/dart/lib/extract.dart, "syntax_error:"); a test holds the two to each other (cmd/rivus/dart_syntax_test.go).
const SyntaxErrorPrefix = "syntax_error:"

// DependencyNotLinkedPrefix starts the message of the load error that the Dart extractor writes (unread set, with the
// directory of the dependency as the package) for a dependency file that is not read as the calls to it name it: it is
// not resolved to a package: URI, or another package of the tree reads another version of the same dependency, so the
// functions have the same IDs (extractor/dart/lib/extract.dart, "dependency_not_linked"). A test holds the two to each
// other (cmd/rivus/dart_depcontext_test.go).
const DependencyNotLinkedPrefix = "dependency_not_linked"

// DependencyNotReadPrefix starts the message of the load error that the Dart extractor writes (unread set, with the file
// that holds the import as the package) for an import of an existing file by a relative path or a file: URI: the file
// is not read, so the calls to it are not followed (extractor/dart/lib/extract.dart, "dependency_not_read"). A test holds
// the two to each other (cmd/rivus/dart_fileuri_test.go).
const DependencyNotReadPrefix = "dependency_not_read"

// PartNotReadPrefix starts the message of the load error that the Dart extractor writes (unread set, with the file that holds
// the `part` directive as the package) for a part file that is not there (extractor/dart/lib/extract.dart, _partNotRead): the
// classes in it are not read, so a call that the extractor made direct on the closed world (Callee.ClosedWorld) may miss an
// override in it. A test holds the two to each other (cmd/rivus/dart_closedworld_test.go).
const PartNotReadPrefix = "part_not_read"

// ConditionalImportNotReadPrefix starts the message of the load error that the Dart extractor writes (not unread, with the file
// that holds the directive as the package) for a file that a conditional import or export names for a configuration that was not
// chosen, and that was not read (not there, in a skipped directory, a test file, a dependency that is not read): the classes in it
// may subclass one of the project's (extractor/dart/lib/extract.dart, _unreadConfigurations). A test holds the two to each
// other (cmd/rivus/dart_closedworld_test.go).
const ConditionalImportNotReadPrefix = "conditional_import_not_read"

// DependencyNotAllowedPrefix starts the message of the load error that the Dart extractor writes (unread set, with the
// directory of the dependency as the package) for a dependency that is outside the places that are trusted (the
// project, the pub cache, the SDKs and -allow-deps-under): it is not read, and its functions are not analysed
// (extractor/dart/lib/extract.dart, "dependency_not_allowed"). A test holds the two to each other (cmd/rivus/dart_test.go).
const DependencyNotAllowedPrefix = "dependency_not_allowed"

// PackageConfigMissingPrefix and PackageConfigOldPrefix start the messages of the load errors that the Dart extractor writes
// (unread set, with the directory of the package) for a package that `dart pub get` was not run in, or was run in before a
// dependency was added: the imports of other packages do not resolve (extractor/dart/lib/extract.dart,
// _missingPackageConfigs). A test holds the two to each other (cmd/rivus/dart_packageconfig_test.go).
const (
	PackageConfigMissingPrefix = "package_config.json is not there"
	PackageConfigOldPrefix     = "package_config.json is old"
)

// ModuleNotIncluded is a Go module under the analysed directory that the load did not take in.
type ModuleNotIncluded struct {
	// Dir is the directory of its go.mod, from the analysed directory; Module is the module path it declares.
	Dir    string `json:"dir"`
	Module string `json:"module,omitempty"`
}

// LoadError records something that could not be read: it maps to the
// missing_source terminal kind.
type LoadError struct {
	Package string `json:"package"`
	Message string `json:"message"`
	// Unread says that the package was read and not built (a type error in it, or in a package it imports): what it
	// holds is not in the analysis. Functions is the number of its functions (with a body) that are not.
	Unread    bool `json:"unread,omitempty"`
	Functions int  `json:"unread_functions,omitempty"`
	// Func is the function that holds what the message says (a compile error of Dart: the declaration around it; a
	// closure of it counts as it): the findings that go through the function carry the message (missing_source).
	Func string `json:"func,omitempty"`
	// UnreadKind is why a package that was read was not built, for the languages whose unread package means that the
	// result lacks code of the project (Go): "type_error" (it does not type-check), "dependency_error" (it imports one that
	// does not), "not_read" or "cgo" (files that use cgo, which was turned off for untrusted code). It makes the run incomplete (summary.incomplete_reasons). It is not written out (the summary carries the reasons). Empty for the other load errors:
	// Dart and Rust leave code unread on purpose (a dependency outside the trusted places), which is not an incomplete run.
	UnreadKind string `json:"-"`
}

// BodyNotRead is a unit (a Go package, `package:name` of Dart) whose functions the extractor left without a body.
type BodyNotRead struct {
	Unit      string `json:"unit"`
	Functions int    `json:"functions"`
}

// FnSkipped is a function whose body the extractor could not read: the compiler's interface stopped on it (Rust:
// rustc_public panics on an async closure; Dart: the analyzer answered otherwise than the extractor was written for), so the function
// is not in the program, and the extractor read the others.
// A call of it is followed as a call to a function with no body.
type FnSkipped struct {
	// Unit is the unit of the function (Rust: the crate).
	Unit string `json:"unit"`
	// Func is the ID of the function, as a call of it names it.
	Func string `json:"func"`
	// Dependency says that the function is code of a dependency, not of the project.
	Dependency bool   `json:"dependency,omitempty"`
	Why        string `json:"why"`
}

// TestsSkipped says what an extractor did not read because the build of the project does not ship it:
// the test files, the tests, examples and benchmarks of a crate, the dependencies that are
// declared for development only. The same shape for every language.
type TestsSkipped struct {
	// Files are the test files that were not read (Go: _test.go; Dart: the files of test/, integration_test/,
	// benchmark/, tool/ and example/ of a package).
	Files int `json:"files"`
	// Targets are the test, example and benchmark targets of a crate that were not built (Rust).
	Targets int `json:"targets,omitempty"`
	// DevDependencies are the dependencies declared for development only, and not reached from the code that is shipped.
	DevDependencies int `json:"dev_dependencies"`
	// DevDependencyNames names them (up to 50).
	DevDependencyNames []string `json:"dev_dependency_names,omitempty"`
	// Notes are what the reader of the result should know (a dependency declared for development that the code uses).
	Notes []string `json:"notes,omitempty"`
	// SkippedDirs are the directories of the project that an extractor did not read because of where they are (Dart:
	// a hidden directory, and `build` at the top), SkippedDirNames names some of them (up to 5). They are not tests:
	// code in them may be shipped. The result says them in summary.skipped_dirs (not in stats.tests_skipped).
	SkippedDirs     int      `json:"skipped_dirs,omitempty"`
	SkippedDirNames []string `json:"skipped_dir_names,omitempty"`
	// OutsideBuildFiles are the files of the project that the build constraints leave out of this configuration (Go:
	// `//go:build ignore`, `_windows.go` on another system), OutsideBuildFileNames names some of them (up to 5). They are
	// not tests: the result says them in summary.outside_configuration (not in stats.tests_skipped).
	OutsideBuildFiles     int      `json:"outside_build_files,omitempty"`
	OutsideBuildFileNames []string `json:"outside_build_file_names,omitempty"`
}

// Add adds the counts of another language.
func (t *TestsSkipped) Add(o *TestsSkipped) *TestsSkipped {
	if o == nil {
		return t
	}
	if t == nil {
		c := *o
		return &c
	}
	t.Files += o.Files
	t.Targets += o.Targets
	t.DevDependencies += o.DevDependencies
	t.DevDependencyNames = append(t.DevDependencyNames, o.DevDependencyNames...)
	t.Notes = append(t.Notes, o.Notes...)
	t.SkippedDirs += o.SkippedDirs
	t.SkippedDirNames = append(t.SkippedDirNames, o.SkippedDirNames...)
	if len(t.SkippedDirNames) > 5 {
		t.SkippedDirNames = t.SkippedDirNames[:5]
	}
	t.OutsideBuildFiles += o.OutsideBuildFiles
	t.OutsideBuildFileNames = append(t.OutsideBuildFileNames, o.OutsideBuildFileNames...)
	if len(t.OutsideBuildFileNames) > 5 {
		t.OutsideBuildFileNames = t.OutsideBuildFileNames[:5]
	}
	return t
}

// Empty is true when nothing was left out.
func (t *TestsSkipped) Empty() bool {
	return t == nil || (t.Files == 0 && t.Targets == 0 && t.DevDependencies == 0)
}

// Describe is the line that says it.
func (t *TestsSkipped) Describe() string {
	var parts []string
	if t.Files > 0 {
		parts = append(parts, fmt.Sprintf("%d test files", t.Files))
	}
	if t.Targets > 0 {
		parts = append(parts, fmt.Sprintf("%d test, example and benchmark targets", t.Targets))
	}
	if t.DevDependencies > 0 {
		parts = append(parts, fmt.Sprintf("%d dependencies declared for development", t.DevDependencies))
	}
	return strings.Join(parts, ", ") + " were not read (--tests reads them: the build does not ship them)"
}

// TypeClass is what the engine asks of a type; the structure of types is not
// carried.
type TypeClass string

const (
	ClassPointer   TypeClass = "pointer"   // the location of the value is what it points to
	ClassInterface TypeClass = "interface" // calls through it are dynamic
	ClassFunc      TypeClass = "func"
	// ClassContainer is a value that refers to elements stored elsewhere (a
	// slice, a map, a channel, a list): like a pointer, its location is what
	// it refers to. An array held by value is a struct.
	ClassContainer TypeClass = "container"
	ClassStruct    TypeClass = "struct" // an aggregate held by value: a struct, an array
	ClassBool      TypeClass = "bool"
	ClassString    TypeClass = "string"
	ClassNumber    TypeClass = "number"
	ClassOther     TypeClass = "other"
)

func (c TypeClass) valid() bool {
	switch c {
	case ClassPointer, ClassInterface, ClassFunc, ClassContainer, ClassStruct, ClassBool, ClassString, ClassNumber, ClassOther, "":
		return true
	}
	return false
}

// Local is a local variable of a function.
type Local struct {
	Name  string    `json:"name,omitempty"`
	Type  TypeID    `json:"type,omitempty"`
	Class TypeClass `json:"class,omitempty"`
}

// Param is a parameter. The receiver is parameter 0. The captured values of a
// closure follow the declared parameters.
type Param struct {
	Name  string    `json:"name,omitempty"`
	Type  TypeID    `json:"type,omitempty"`
	Class TypeClass `json:"class,omitempty"`
	// Display is the type as a reader writes it (package names, not import
	// paths).
	Display  string `json:"display,omitempty"`
	Captured bool   `json:"captured,omitempty"`
}

// Func is a function.
type Func struct {
	ID      FuncID   `json:"id"`
	Params  []Param  `json:"params,omitempty"`
	Results []TypeID `json:"results,omitempty"`
	Locals  []Local  `json:"locals,omitempty"`
	// Blocks[0] is the entry.
	Blocks []Block `json:"blocks"`
	// Roots lists the blocks where execution can begin: the entry, and for a
	// function with a deferred recover the block that runs after a panic.
	// The entry is always a root. A root has no predecessor.
	Roots []BlockID `json:"roots,omitempty"`
	Pos   Pos       `json:"pos,omitempty"`
	// End is just past the last character of the source of the function. It is not set for a function
	// that has no source of its own (one that the compiler or the extractor made). When it is set, Pos
	// has a line, and End is in the file of Pos, on that line or a later one (Validate refuses the rest).
	End Pos `json:"end,omitzero"`
	// File is the file the positions of the function are in, unless one
	// says otherwise: a position that says where (an offset, a line, a column
	// or a length) and has no file has this one. It keeps the stream small (a
	// path is most of a position). A position that has only a file is read as
	// it is; a writer that gives a position with numbers and no file in a
	// function that has a file gets it back with the file of the function.
	File     string `json:"file,omitempty"`
	Exported bool   `json:"exported,omitempty"`
	// Entry marks where the program starts: main, and the initialisation of a
	// package. What no entry reaches (a helper that only the tests use, a
	// mock) is not part of the program that runs.
	Entry bool `json:"entry,omitempty"`
	// Init marks the initializer of a variable (the function that stores its value, named
	// "<global>$init"): it runs when the variable is first read, so it is an entry, but it
	// is not where a program starts: a library that has only these still starts from its
	// exported functions.
	Init bool `json:"init,omitempty"`
	// Symbol is the name the rules use for the function: the declared
	// function or method (empty for an anonymous or a synthetic function).
	Symbol string `json:"symbol,omitempty"`
	// Recv is true when parameter 0 is the receiver of a method.
	Recv bool `json:"recv,omitempty"`
	// Dep marks a function of a dependency: it is there so that calls into
	// it can be followed, but it is not part of the code being analysed.
	Dep bool `json:"dep,omitempty"`
	// Private marks a function that the code of its own crate only can call: the source says it has no
	// `pub` (Rust). Its callers are all among the functions that are read, wherever the program starts.
	// No mark says nothing (an extractor that does not know, or a function that may be called from outside).
	Private bool `json:"private,omitempty"`
	// ExternalEntry marks a function that another program can call by its symbol (`#[no_mangle]`,
	// `#[export_name]`, `extern "C"`, anything of a crate built as a library of C): a program that has
	// one is called from outside, so its callers are not all read (Rust).
	ExternalEntry bool `json:"external_entry,omitempty"`
	// Overrides are the symbols of the methods of the supertypes that this method overrides or
	// implements (an extractor lists them, outside the language's own library). One of them
	// that no function of the code being analysed has as its symbol is a method that a
	// framework declares: this one is called by the framework, and the program does not
	// start there (Program.FrameworkCallbacks). Dart only for now.
	Overrides []string `json:"overrides,omitempty"`
}

// EdgeKind says how control goes from a block to another.
type EdgeKind string

const (
	EdgeNormal    EdgeKind = "normal"
	EdgeTrue      EdgeKind = "true"
	EdgeFalse     EdgeKind = "false"
	EdgeException EdgeKind = "exception"
	// EdgeDefer leads to the code that runs deferred calls at the exit.
	EdgeDefer EdgeKind = "defer"
	// EdgeBack is a loop's back edge; it is an annotation on a normal edge.
	EdgeBack EdgeKind = "back"
)

// Edge is a successor of a block.
type Edge struct {
	To   BlockID  `json:"to"`
	Kind EdgeKind `json:"kind"`
}

// Block is a basic block: instructions, a terminator, and the edges out.
type Block struct {
	ID     BlockID `json:"id"`
	Instrs []Instr `json:"instrs,omitempty"`
	Term   Term    `json:"term"`
	// Succs are the edges out. The terminator decides which are required: a
	// jump has one normal (or back) edge, a branch has a true and a false
	// edge. Exception edges may be added to a block that ends in a call, or
	// in a throw; they are taken instead of the normal edge.
	Succs []Edge `json:"succs,omitempty"`
}

// TermKind is the kind of a terminator.
type TermKind string

const (
	TermJump        TermKind = "jump"
	TermBranch      TermKind = "branch"
	TermReturn      TermKind = "return"
	TermThrow       TermKind = "throw"
	TermUnreachable TermKind = "unreachable"
)

// Term ends a block.
type Term struct {
	Kind TermKind `json:"kind"`
	// Cond is the condition of a branch: a local that holds it. CondPos is
	// the source range of the condition, from which a readable form is cut.
	Cond    LocalID `json:"cond,omitempty"`
	CondPos Pos     `json:"cond_pos,omitempty"`
	// Values are the returned values (return) or the thrown value (throw).
	Values []LocalID `json:"values,omitempty"`
	Pos    Pos       `json:"pos,omitempty"`
	// Suspends says that an `async` function may give control back to its caller at the end of the block (Dart `await`, and
	// `yield` in `async*`): what follows then runs later, maybe after the caller went on. Set on a jump.
	Suspends bool `json:"suspends,omitempty"`
}

// Op is an instruction.
type Op string

const (
	OpConst          Op = "const"
	OpParam          Op = "param"
	OpCopy           Op = "copy"
	OpUnop           Op = "unop"
	OpBinop          Op = "binop"
	OpConvert        Op = "convert"
	OpTypeAssert     Op = "type_assert"
	OpAlloc          Op = "alloc"
	OpLoad           Op = "load"
	OpStore          Op = "store"
	OpAddrOf         Op = "addr_of"
	OpFieldLoad      Op = "field_load"
	OpFieldStore     Op = "field_store"
	OpIndexLoad      Op = "index_load"
	OpIndexStore     Op = "index_store"
	OpGlobalLoad     Op = "global_load"
	OpGlobalStore    Op = "global_store"
	OpMakeClosure    Op = "make_closure"
	OpCall           Op = "call"
	OpExceptionValue Op = "exception_value"
	OpUnsupported    Op = "unsupported"
)

// ConstKind is the kind of a constant.
type ConstKind string

const (
	ConstString ConstKind = "string"
	ConstInt    ConstKind = "int"
	ConstFloat  ConstKind = "float"
	ConstBool   ConstKind = "bool"
	ConstNil    ConstKind = "nil"
)

// Const is a literal. A string keeps its whole content. If an extractor must
// cut it, it says so: Truncated is true.
type Const struct {
	Kind      ConstKind `json:"kind"`
	Value     string    `json:"value,omitempty"`
	Truncated bool      `json:"truncated,omitempty"`
}

// StepKind is the kind of a step in an access path.
type StepKind string

const (
	StepField StepKind = "field"
	StepIndex StepKind = "index"
	StepDeref StepKind = "deref"
)

// Step is one step of the path of an addr_of: x.f[i] is field f, then index. Go gives an addr_of whose only step is an index the
// index as a second argument when it is not a constant.
// The index value is not recorded but for a constant one below a small bound: an index step then has the number k+1 of the
// element k in Field, as a decimal (the same as Instr.Index of an index_load of it: Go, where the element is not a pointer or a
// container); an empty Field is any element. The engine does not otherwise distinguish elements. A field step has the name.
type Step struct {
	Kind  StepKind `json:"kind"`
	Field string   `json:"field,omitempty"`
}

// ElemNumber is the number k+1 of the element that an index step names (Field), and false for any element.
func (s Step) ElemNumber() (int, bool) {
	if s.Kind != StepIndex || s.Field == "" {
		return 0, false
	}
	k, err := strconv.Atoi(s.Field)
	return k, err == nil && k > 0
}

// IndexStep is the index step of the element k+1 (0: any element).
func IndexStep(elem int) Step {
	if elem <= 0 {
		return Step{Kind: StepIndex}
	}
	return Step{Kind: StepIndex, Field: strconv.Itoa(elem)}
}

// CalleeKind says how the callee is known.
type CalleeKind string

const (
	// CalleeStatic: the function is known; Symbol names it. All of Args are
	// the arguments (the receiver first for a method).
	CalleeStatic CalleeKind = "static"
	// CalleeDynamic: a call through an interface or a virtual method. Symbol
	// is the method; Candidates are the implementations the extractor knows.
	// Args[0] is the receiver.
	CalleeDynamic CalleeKind = "dynamic"
	// CalleeValue: a call of a function value. Args[0] is the value.
	CalleeValue CalleeKind = "value"
)

// ValueCand is a function a call of a function value may reach.
type ValueCand struct {
	ID FuncID
	// Symbol is the name the rules use for it: the symbol of the function if
	// the program has it, else its ID (a function without a body is known by
	// the name it is called by).
	Symbol string
	// Recv is true when the first argument of the call is the receiver of the
	// method (a method taken as a value of a function: `(*T).M`).
	Recv bool
	// Param is the parameter of the function that holds the call, when the
	// function reaches the value only through that parameter: the callers
	// decide which of the candidates is called (a guard follows the flow).
	// -1 when the function is chosen in the function itself.
	Param int
	// Returned is set when the closure reached the call as the value that a called function returned (valuecalls): it
	// was made in that function, and the values it captured are not at hand where it is called.
	Returned bool
	// Bind is the instruction that made the closure, when it was made in the
	// function that holds the call and captured values (they are values of that
	// function): the candidate is called with them.
	Bind *Binding
}

// Binding is the place of an instruction in a function.
type Binding struct{ Block, Instr int }

// UnresolvedGlobal is the number in UnresolvedParams (and in Callee.ValueUnresolvedParams) that stands for a global variable that
// holds the function that is called, where the parameters are 0 and above.
const UnresolvedGlobal = -1

// Callee is the target of a call.
type Callee struct {
	Kind CalleeKind `json:"kind"`
	// Func is the function a static call reaches (empty for a builtin).
	Func FuncID `json:"func,omitempty"`
	// Symbol is the name the rules use: for a static call, the declared
	// function or method (empty for an anonymous function); for a dynamic
	// call, the interface or virtual method; for a builtin, "builtin.<name>".
	Symbol string `json:"symbol,omitempty"`
	// Recv is true when Args[0] of a static call is the receiver of the
	// method (a dynamic call always has the receiver first).
	Recv       bool     `json:"recv,omitempty"`
	Candidates []FuncID `json:"candidates,omitempty"`
	// Implicit are the functions that a call of a function without a body (of the standard library) makes in
	// its own code, on what it is given: the methods that fmt calls on its operands, the function value that
	// sort.Search calls. They are not in the call as it is written, so they are not Candidates (no dispatch
	// follows them): the call graph lists them as the implicit edges of the site. Only the Go extractor sets
	// them, from a table of the standard library (goir/stdcalls.go). Not in the JSON stream (the stream is the
	// other extractors' way in, and its shape is versioned): they are kept by the spill of the run (irspill).
	Implicit []FuncID `json:"-"`
	// ImplicitUnknown says that the call may also call functions that Implicit does not name: the table
	// knows the function calls something on an operand, and the extractor could not tell which type or
	// function value the operand is.
	ImplicitUnknown bool `json:"-"`
	// ImplicitOperand is the index of the argument that Implicit and ImplicitUnknown are about: the operands that fmt
	// prints (the slice of the variadic parameter), the error that errors.Is asks, the value that sort.Sort asks.
	// The analysis gives it, as the receiver, to the functions of Implicit. Meaningful only when Implicit is not empty or
	// ImplicitUnknown is set. Not in the JSON stream, like them.
	ImplicitOperand int `json:"-"`
	// ValueCands are the functions a call of a function value may reach, with
	// the names the rules use for them. They are not part of the stream: the
	// core fills them in (internal/valuecalls), so that the sites and the
	// graph see the same ones.
	ValueCands []ValueCand `json:"-"`
	// ValueLimit says why a call of a function value has no ValueCands although the functions
	// were found: rivus left them out because of its own limit, which is not the same as the
	// function not being known. "candidate_limit": more functions than the limit flow to the
	// value (ValueFound of them); "caller_depth_limit": the callers were not followed far
	// enough to find any. Empty when nothing was cut.
	ValueLimit string `json:"-"`
	ValueFound int    `json:"-"`
	// ValueLimitParams are, when ValueLimit is "candidate_limit", the parameters of the function that the called value
	// came through (the one parameter, when it is one): what is passed there is called, and not followed. Not in the stream.
	ValueLimitParams []int `json:"-"`
	// ValueUnresolvedParams are, when the call has no candidate and the callers did not give one, the parameter of the
	// function that the called value came through, also through a field or an element of what the parameter holds: what a
	// caller passes there is called, and which function it is, is not known. Not in the stream.
	ValueUnresolvedParams []int `json:"-"`
	// ValueWhy is, when ValueLimit is "partial" (ValueCands are set, ValueFound of them), why not
	// every caller's value could be followed: the causes, sorted.
	ValueWhy []string `json:"-"`
	// ValueElems is set when the candidates are what a slice or a channel of the function holds, and it may hold more than
	// one value (internal/valuecalls, localstore.go): which of them is read is not told apart (the closures that a loop
	// made, each with the values of its own iteration, are one). Not in the stream.
	ValueElems bool `json:"-"`
	// RecvBox says that the receiver (Args[0]) of a call of closures is the address of the box that holds the closure
	// (`(self.f)(x)` with `f: Box<dyn FnMut(..)>`), not the address of the closure: the analysis reads what the address
	// holds before it gives it to a closure as its environment (internal/valuecalls, boxedfn.go). Not in the stream.
	RecvBox bool `json:"-"`
	// NarrowedFrom is the number of candidates a call through Fn::call (Rust) had before the
	// candidates were narrowed to the functions that flow to the receiver (internal/valuecalls); 0 when
	// they were not. NarrowBasis is the assumption the narrowing rests on ("closed_world_entry", or empty
	// when the receiver was made in the function itself), and NarrowCallers says where the receiver came
	// from, for the text of the uncertainty.
	NarrowedFrom int    `json:"-"`
	NarrowBasis  string `json:"-"`
	// CandParam is, for the candidates that came to the receiver only through one parameter of the
	// function that holds the call, that parameter: the callers know which function they passed.
	CandParam  map[FuncID]int `json:"-"`
	NarrowFrom string         `json:"-"`
	// CandEnv is, for the candidates that came to the receiver of a call inside a closure that a function returned
	// (`wrap_fn`'s `move |s| f(s)`), the field of the environment of that closure that holds them: one closure serves every
	// call of the function that made it, so which candidate is called is told by the call that made the environment.
	// EnvGiven is on the call of such a closure (the caller), and says, for each of those fields, the functions that the call
	// that made the environment gave; absent when that is not known (internal/valuecalls, envfield.go). Not in the stream.
	CandEnv  map[FuncID]string   `json:"-"`
	EnvGiven map[string][]FuncID `json:"-"`
	// Makes is set on a static call of a generative constructor (Dart): what the call returns is an object of
	// exactly this class, not of a subclass. A factory, a `super(...)` and `this.named(...)` of a constructor
	// do not have it.
	Makes TypeID `json:"makes,omitempty"`
	// Inherit says, of a dynamic call through an instance method (Dart), which candidate the classes run that declare no
	// such method and take it from a superclass or a mixin. An object made as one of them runs that candidate and no
	// other. A class that is not here runs what it declares, or it is not known what it runs.
	Inherit map[TypeID]FuncID `json:"inherit,omitempty"`
	// Super marks a dynamic call written on `super` (Dart, in a mixin): which of the candidates runs is not decided by
	// the class of the receiver.
	Super bool `json:"super,omitempty"`
	// FFI marks a call of a foreign function (an extern "C" function of Rust): the
	// call leaves the language, and what happens in it is not code that can be read.
	FFI bool `json:"ffi,omitempty"`
	// ClosedWorld marks a static call of an instance member that the extractor made direct on an assumption: the class
	// is the project's own and has one candidate in the code that was read, so no code that was not read (the tests that
	// were left out, a package that was not read) is taken to subclass it (Dart: Program.singleRootCandidate). The
	// result counts these calls (summary.closed_world). ClosedWorldDoubt says that the extractor read something that
	// speaks against the assumption (a part file that is not there, a package_config.json that is not there or old, a
	// dependency that was refused, the file of a conditional import that was not chosen and not read): the flows through the call carry
	// closed_world_assumed.
	ClosedWorld      bool `json:"closed_world,omitempty"`
	ClosedWorldDoubt bool `json:"closed_world_doubt,omitempty"`
	// FuncType is, for a call of a function value, the static type of the value that is called, as a key of
	// Program.FuncTypes (Dart): a function whose type is not a subtype of it cannot be the value. Empty when the
	// extractor does not say (the type is dynamic or Function, or names a type parameter).
	FuncType string `json:"func_type,omitempty"`
	// Exact says that a call through an interface reaches its one candidate for certain: the receiver was made in the
	// function that holds the call from a value of one concrete type, and nothing else can reach it there (Go:
	// goir/exactrecv.go). The call carries no dynamic_dispatch. Not in the JSON stream (the spill of the run keeps it).
	Exact bool `json:"-"`
}

// Instr is an instruction. Which fields are used depends on Op (see Validate
// for the exact shape of each).
type Instr struct {
	Op Op `json:"op"`
	// Dsts are the locals written. Every op writes at most one, except a
	// call (one per result) and a type_assert (the value, and the success
	// flag when the assertion is of the comma-ok form).
	Dsts []LocalID `json:"dsts,omitempty"`
	Args []LocalID `json:"args,omitempty"`

	// Const is the literal of a const. On a param (Dart) it is the constant the parameter holds when a call leaves it out
	// (the argument of an omitted parameter is nil in the call); unset: it has none, or the extractor could not tell it.
	// On a global_load (Dart) it is the constant value of the variable that is read (a `const`), which is not nil; unset: the
	// analyzer knows none, or it is not a bool, an int or a string.
	Const *Const `json:"const,omitempty"`
	// Operator is the operator of a unop or a binop, as the language writes
	// it. For a convert it names the kind of conversion: "convert" (a value
	// of another type), "make_interface", "change_interface" or
	// "slice_to_array_pointer". On a field_load (Dart), "erased" says that the
	// field is declared of a type parameter and the type read may hold an
	// object: the code that stored into it may have stored a reference where a
	// value is read, or a value where a reference is read. On a field_store
	// (Dart), "erased" says that the field is declared of a type parameter: a
	// parameter stored there may be a reference in the caller. On a field_load (Dart) that is not "erased", "open" says that
	// the value read may not be what is stored in that field: a getter or noSuchMethod that was not lowered may answer it.
	Operator string `json:"operator,omitempty"`
	// Index is the position of a param. Go and Dart also set it on two other instructions: an index_load or an index_store
	// that reads or writes the element k of an array, a slice or a list, where the index is a constant below a small bound,
	// has k+1 (0: any element). Go also sets it on a keyed one, the lookup or the update of the constant integer key k of a
	// map that has a cell of its own (internal/frontend/goir/mapelem.go), and on the delete of such a key, which it lowers as
	// the update of the key with the zero value. The alloc of such a map, whose deletes are that, has 1. A call of the builtin append (Go) has n+1 when the length n of the slice it appends to
	// is known and below that bound: the elements it adds come at n, n+1, ... (internal/frontend/goir/slicelen.go; 0: not known). A copy that is a
	// View of a slice expression has k+1 when its low bound is the constant k below that small bound (no low bound is 0): the
	// element j of the view is the element k+j of the source, and 1 says that the places are kept (0: the low bound is not a constant:
	// the first element of the view may not be any one of the source).
	Index int `json:"index,omitempty"`
	// Type is the type of an alloc, a convert or a type_assert. On a call (Dart: the iter.next of an `await for`, and a member of
	// Stream that hands out elements) it is the type of the value received, which the param_type rules match. Class is the
	// class of the type an alloc allocates (the value it holds), which tells
	// what the zero value of a promoted variable is.
	Type  TypeID    `json:"type,omitempty"`
	Class TypeClass `json:"class,omitempty"`
	// Field is the field of a field_load or a field_store.
	Field string `json:"field,omitempty"`
	// Uncalled is set on a field_load (field_store) of a member of a dynamic value (Dart) when more getters (setters) of
	// that name than ValueEnumerateMost may be what it reads (writes): it is how many there are. None of them is called (the
	// instruction reads the field only), and the analysis says so where it is (candidate_limit). Zero otherwise.
	Uncalled int `json:"uncalled,omitempty"`
	// Path is the path of an addr_of.
	Path []Step `json:"path,omitempty"`
	// Global is the variable of a global_load, a global_store, or an addr_of
	// that takes the address of a global (no argument then).
	Global string `json:"global,omitempty"`
	// Func is the function of a make_closure; of an alloc of the environment of a closure (Rust), the function of that closure
	// (when its body is read). ir.Targets takes it as an edge in both.
	Func FuncID `json:"func,omitempty"`
	// View marks a copy that shares memory with its source (a slice of an
	// array): the elements are the same elements.
	View bool `json:"view,omitempty"`
	// Folded marks a field or index access that went through an address: a
	// load or a store of x.f or x[i], where the address computation was
	// folded into the access.
	Folded bool `json:"folded,omitempty"`
	// Keyed marks an index access by key: a lookup in a map or a string, or
	// a store into a map. The index is a key, not a position.
	Keyed bool `json:"keyed,omitempty"`
	// CharRead marks an instruction (an index_load, a field_load or a call)
	// whose result is one element of a text: a byte or a rune of a string,
	// or one element of the code units, the bytes or the runes of one (Go:
	// also a byte or a rune out of any slice or array: the extractor does not
	// tell a text from binary data). An
	// extractor that does not set it says nothing: the instruction is then
	// not taken as a character read by what this attribute carries.
	CharRead bool `json:"char_read,omitempty"`

	Callee *Callee `json:"callee,omitempty"`
	// Go, Defer and Await are the flags of a call.
	Go    bool `json:"go,omitempty"`
	Defer bool `json:"defer,omitempty"`
	Await bool `json:"await,omitempty"`

	// Reason says why an extractor could not express a construct
	// (unsupported).
	Reason string `json:"reason,omitempty"`

	Pos Pos `json:"pos,omitempty"`
	// AddrPos is the position of the address computation that a field or an
	// index access folded into itself (&x.f in *&x.f).
	AddrPos Pos `json:"addr_pos,omitempty"`
	// ArgPos are the source ranges of the arguments of a call, when the
	// extractor knows them (parallel to Args, or empty).
	ArgPos []Pos `json:"arg_pos,omitempty"`
	// ArgNames are the names of the named parameters that the operands of a call are for (parallel to
	// Args, or empty; "" for an operand that is not a named parameter, and for the receiver). A language
	// with named arguments (Dart) puts them after the positional ones, by name, so the position of one
	// depends on the declaration; a rule that says `named: kind` finds it by this name. It names the
	// parameters of the callee, so an argument that the call leaves out still has its name (and holds
	// nil). Empty for a language without named arguments, and for a callee the extractor could not resolve.
	ArgNames []string `json:"arg_names,omitempty"`
	// HeldArg is k+1 for a call whose argument k (as a model names it, `argk`: the receiver is not counted) the instructions
	// before it have put in the receiver as an element (Dart: `l.add(x)` of an object). A model that moves that argument to
	// the receiver as a whole says nothing more than that, so the argument is copied into the elements instead, field by field
	// (internal/taint). 0: none.
	HeldArg int `json:"held_arg,omitempty"`
	// Elems says that a call hands out an element of its first operand, or a new collection of its elements (Dart: `l.first`,
	// `l.toList()`, `List.of(l)`). A model of rivus's own that moves that operand, or its elements, to the result says nothing
	// more than that and would read every field of every element, so the move is not made (nor the default of a call that has
	// no model): the engine reads the elements into the result instead, field by field (internal/taint). The same for the
	// entries of a map that a call puts in a map (ElemsEntries: `Map.of(m)`, `o.addAll(m)`). It also says that
	// the elements of the result are what the function given to the call returns (ElemsMapped). Empty: none of these.
	Elems Elems `json:"elems,omitempty"`
}

// Elems is what a call says of the elements it hands out (Instr.Elems).
type Elems string

// The values of Instr.Elems: one element of it, or a new collection of its elements.
const (
	ElemsElement Elems = "element"
	ElemsCopy    Elems = "copy"
	// ElemsMapped says that the elements of the result are what the function given to the call returns (`l.map(f)`): the
	// engine writes what a bundled row of calls returns into the elements of the result, not to the result as a whole.
	ElemsMapped Elems = "mapped"
	// ElemsEntries says that the entries of a map operand are put in a map, each at its own place: the new map that is the
	// result of a constructor (`Map.of(m)`), or the receiver (`o.addAll(m)`, the operand being the argument).
	ElemsEntries Elems = "entries"
)

// HandsOut says whether the call hands out what its operand holds (ElemsElement, ElemsCopy, ElemsEntries), so that a
// bundled move of the operand as a whole is not made.
func (e Elems) HandsOut() bool { return e == ElemsElement || e == ElemsCopy || e == ElemsEntries }

// Implementations lists the known implementations of an interface method:
// the answer to the question "which functions can this call reach", for the
// rules that apply to every implementation (match: implementations).
type Implementations struct {
	Method string   `json:"method"`
	Impls  []FuncID `json:"impls"`
}

// FuncType is a function type of the program (Dart): the functions that the program uses as values and have this type
// (Funcs), and the static types of called values (Callee.FuncType) that this type is not a subtype of (NotSubtypeOf).
// A call of a value whose static type is one of those does not reach Funcs: the language's types are sound, so the
// value that a variable of a function type holds has a subtype of that type. A function that no record names is never
// left out of a call.
type FuncType struct {
	ID           string   `json:"id"`
	Funcs        []FuncID `json:"funcs,omitempty"`
	NotSubtypeOf []string `json:"not_subtype_of,omitempty"`
}

// BoxedWrite is a type whose values can be written with no instruction showing it, by what was given a pointer that reaches them.
type BoxedWrite struct {
	Type TypeID
	// Held says that they are elements of a slice or an array, whose address the callee so has; without it they are behind a
	// pointer inside the data, which need not be the address of an element.
	Held bool
}

// TypeInfo says what a class is a subtype of: the types it extends,
// implements and mixes in, directly, and which fields it declares itself.
// The type IDs are those of the parameters (Param.Type).
type TypeInfo struct {
	ID     TypeID   `json:"id"`
	Supers []TypeID `json:"supers,omitempty"`
	// Fields are the instance fields the type declares itself (not those of its
	// supertypes), in the order of the source, under the names a field_load and a
	// field_store of this type use (Instr.Field).
	Fields []FieldInfo `json:"fields,omitempty"`
	// Writes says where the fields of the type may be written. Only the Go extractor tells it. It runs in the process: it is
	// not part of the stream.
	Writes FieldWrites `json:"-"`
	// Underlying is set only in Declarations, for a DefinedType, which has no supertypes and no fields.
	Underlying TypeID `json:"-"`
}

// DefinedType says what a named type that is no struct is declared as (Go's `type S []T`, `type kind uint8`): the slice,
// map, array, pointer, channel, basic, function or interface type that its values are. A generic type, and one declared in
// a function, is not listed. Only the Go extractor writes it.
type DefinedType struct {
	ID         TypeID `json:"id"`
	Underlying TypeID `json:"underlying"`
}

// FieldWrites says which code may write the fields of a struct type, from the least to the most that is known.
type FieldWrites uint8

const (
	// WritesUnseen: a field may be written where no field_store is seen: a value that can reach the type is converted to
	// another type or to unsafe.Pointer, is given to a function whose body is not read, or is converted to an interface and
	// reflection reaches the type from it without passing an unexported field.
	WritesUnseen FieldWrites = iota
	// WritesReadOnly: a value that can reach the type is converted to an interface, but reflection reaches the type only
	// behind an unexported field, where it can read and change nothing. It may still copy a whole value of a type that holds
	// it, the fields together.
	WritesReadOnly
	// WritesSealed: every write of a field is an instruction of the program: no value that can reach the type is converted
	// to an interface, to another type or to unsafe.Pointer, or given to a function whose body is not read.
	WritesSealed
)

// FieldInfo is one field of a TypeInfo.
type FieldInfo struct {
	Name string `json:"name"`
	// Type is the declared type of the field, when the extractor knows it.
	Type TypeID `json:"type,omitempty"`
	// Final says that only the making of an object writes the field (Dart: `final` and not `late`): no other code can, whether
	// it is read or not. Only the Dart extractor tells it.
	Final bool `json:"final,omitempty"`
	// Func is the signature of the type, when it is a function type (Go, whatever name it has). The Go extractor runs in
	// the process: it is not part of the stream.
	Func *FuncShape `json:"-"`
}

// FuncShape is what a rule asks of a function type.
type FuncShape struct{ Params int }

// Program is what an extractor produces: functions, and the facts about the
// whole program that the core cannot get from a function alone.
type Program struct {
	Funcs []*Func           `json:"funcs"`
	Impls []Implementations `json:"implementations,omitempty"`
	// Types are the supertypes of the classes the program has, for the rules
	// that speak of "every subclass of" (extends:).
	Types []TypeInfo `json:"types,omitempty"`
	// LibraryTypes are the struct types of the Go packages none of whose functions was converted (the standard library mostly),
	// kept apart from Types: they only say that a field a rule names is declared, where the program never uses its name. The Go
	// extractor runs in the process: they are not part of the stream.
	LibraryTypes []TypeInfo `json:"-"`
	// DefinedTypes are the named types that are no struct, and LibraryDefinedTypes those of the packages of LibraryTypes,
	// which are not part of the stream either. Both are asked through Declarations.Underlying.
	DefinedTypes        []DefinedType `json:"defined_types,omitempty"`
	LibraryDefinedTypes []DefinedType `json:"-"`
	// Globals are the package variables the functions use.
	Globals []Global `json:"globals,omitempty"`
	// TypeAliases are the names that stand for another type (Go's `type A = B`).
	// A type in the IR keeps the name the code used; a rule that names the
	// alias and one that names the type behind it both match.
	TypeAliases []TypeAlias `json:"type_aliases,omitempty"`
	// NamedTypes are the named pointer, slice and array types (Go's `type P *T`, `type S []T`) through which a field is
	// reached or a value is converted, each with the type it is declared as, for what is told by the struct of a value. The
	// Go extractor runs in the process: they are not part of the stream.
	NamedTypes []TypeAlias `json:"-"`
	// BoxedWrites are the types that a write can reach inside the data of what a pointer points to, where a Go function
	// converts it to an interface or to unsafe.Pointer. The Go extractor runs in the process: they are not part of the
	// stream.
	BoxedWrites []BoxedWrite `json:"-"`
	// Instances are the names with type arguments that the functions of a Go program use (methods of generic types and
	// interfaces, types of parameters), for the rows that name them without (model.Rules.ExpandInstances). The Go
	// extractor runs in the process: they are not part of the stream.
	Instances []string `json:"-"`
	// The texts an extractor in another process writes, because the core
	// cannot ask it for them (see StreamTexts).
	Texts     []TextGroup `json:"texts,omitempty"`
	CallTexts []CallText  `json:"call_texts,omitempty"`
	FuncTexts []FuncText  `json:"func_texts,omitempty"`
	// LoadErrors are what the extractor could not read.
	LoadErrors []LoadError `json:"load_errors,omitempty"`
	// CallerMarks says that the extractor marks the functions that the code of their crate only can call (Func.Private)
	// and the functions that another program can call by their symbol (Func.ExternalEntry): a function without a mark
	// is then one that may be called from outside. An extractor that does not say so (an older one) leaves no
	// function private, and the program is not read as a closed world: nothing is known of what calls it.
	CallerMarks bool `json:"caller_marks,omitempty"`
	// TestsSkipped is what was not read because the build does not ship it.
	TestsSkipped *TestsSkipped `json:"tests_skipped,omitempty"`
	// BodiesNotRead is what the extractor did not read because it was told the models stand for the package:
	// per unit, how many functions it has that were left without a body. Empty
	// when the extractor was told no such package.
	BodiesNotRead []BodyNotRead `json:"bodies_not_read,omitempty"`
	// DepsNotRead are the dependencies that the code reaches and the extractor did not read, because it
	// was told to read the project's own packages only (-own-packages-only). Empty when it was not told so.
	DepsNotRead []string `json:"deps_not_read,omitempty"`
	// FnSkipped are the functions whose body the extractor could not read, one by one (see FnSkipped).
	FnSkipped []FnSkipped `json:"fn_skipped,omitempty"`
	// FuncTypes are the types of the functions that the program uses as values (see FuncType).
	FuncTypes []FuncType `json:"func_types,omitempty"`

	// ClosedWorldCalls is how many calls the extractor made direct on a closed world (Callee.ClosedWorld), and
	// ClosedWorldDoubted how many of them it also marked with evidence against it (Callee.ClosedWorldDoubt). Counted by the
	// reader over the functions of the stream, before any is dropped. Not part of the stream.
	ClosedWorldCalls   int `json:"-"`
	ClosedWorldDoubted int `json:"-"`

	// Files are the source files named by the positions, set by the reader
	// before the functions of dependencies that nothing reaches are dropped
	// (SourceFiles). Not part of the stream.
	Files []string `json:"-"`

	// ValuesResolved is set when the calls of function values have their
	// ValueCands (internal/valuecalls).
	ValuesResolved bool `json:"-"`
	// canonType is the table that CanonType made last.
	canonType atomic.Pointer[aliasTable] `json:"-"`
	// Narrowing counts what the narrowing of the candidates of Fn::call did (internal/valuecalls).
	Narrowing *NarrowStats `json:"-"`
}

// Kinds of text.
const (
	TextSnippet = "snippet" // the statement around a position
	TextExpr    = "expr"    // the normalized expression at a position
	TextCond    = "cond"    // the condition of the branch around a position
)

// TextGroup is one text and every position it is the text of. Many
// positions share a statement, so the text is written once.
type TextGroup struct {
	Kind    string `json:"kind"`
	File    string `json:"file"`
	Text    string `json:"text"`
	Offsets []int  `json:"offsets"`
}

// CallText is the text of a call as written, and of each of its arguments
// (the receiver is not counted).
type CallText struct {
	File   string   `json:"file"`
	Offset int      `json:"offset"`
	Call   string   `json:"call,omitempty"`
	Args   []string `json:"args,omitempty"`
}

// FuncText is the normalized body of a function (what the body fingerprint is
// made of) and its source, cut at a number of lines.
type FuncText struct {
	Func   FuncID `json:"func"`
	Body   string `json:"body,omitempty"`
	Source string `json:"source,omitempty"`
}

// Global is a package variable (or a static): where it is declared.
type Global struct {
	Name string `json:"name"`
	Type TypeID `json:"type,omitempty"`
	Pos  Pos    `json:"pos,omitempty"`
}

// SourceFiles lists the files the program's positions name, sorted: the
// source files an extractor read that left a trace in the IR. A function that
// PruneDeps drops is listed too when this is called before it.
func (p *Program) SourceFiles() []string {
	set := fileSet{}
	for _, f := range p.Funcs {
		if f != nil {
			set.addFunc(f)
		}
	}
	set.addProgram(p)
	return set.list()
}

// fileSet collects the files that positions name.
type fileSet map[string]bool

func (s fileSet) add(f string) {
	if f != "" {
		s[f] = true
	}
}

func (s fileSet) addFunc(f *Func) {
	s.add(f.File)
	s.add(f.Pos.File)
	for bi := range f.Blocks {
		b := &f.Blocks[bi]
		for ii := range b.Instrs {
			in := &b.Instrs[ii]
			s.add(in.Pos.File)
			s.add(in.AddrPos.File)
			for _, a := range in.ArgPos {
				s.add(a.File)
			}
		}
		s.add(b.Term.Pos.File)
		s.add(b.Term.CondPos.File)
	}
}

// addProgram adds the files of what is not a function: the globals and the texts.
func (s fileSet) addProgram(p *Program) {
	for _, g := range p.Globals {
		s.add(g.Pos.File)
	}
	for _, t := range p.Texts {
		s.add(t.File)
	}
	for _, t := range p.CallTexts {
		s.add(t.File)
	}
}

func (s fileSet) list() []string {
	out := make([]string, 0, len(s))
	for f := range s {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

// The reasons of Callee.ValueLimit.
const (
	ValueCandidateLimit = "candidate_limit"
	// ValueEnumerateMost is the number of candidates beyond which the enumeration of a call of a function value (Dart,
	// internal/valuecalls) leaves the call unresolved (8 until 2026-11-22, then 32: measured, and the cost did
	// not change on the benches).
	ValueEnumerateMost = 32
	// NarrowOriginMost is the number of functions beyond which the narrowing of Rust's Fn::call by the origin of the
	// receiver (internal/valuecalls/narrow.go, decide) does not narrow: the call keeps every candidate. It limits the work
	// of walking the origins, not the candidates; a larger value narrows more, so the edges are fewer. At 32 the 34
	// closures passed to one helper were not narrowed.
	NarrowOriginMost      = 1024
	ValueCallerDepthLimit = "caller_depth_limit"
	// ValuePartial: some functions were found (they are ValueCands) but not every caller's value
	// could be followed, so the candidates are not known to be all of them.
	ValuePartial = "partial"
)

// ValueCallerDepth is how many calls up the arguments of a function value are followed (internal/valuecalls).
const ValueCallerDepth = 3

// CallersCut reports that callers of the function value were left out because they are further up than ValueCallerDepth,
// whether or not some functions were found nearer.
func (c *Callee) CallersCut() bool {
	return c.ValueLimit == ValueCallerDepthLimit || c.ValueLimit == ValuePartial && slices.Contains(c.ValueWhy, ValueWhyDepth)
}

// The causes in Callee.ValueWhy.
const (
	ValueWhyUntraced = "untraced_value" // a caller passes a value that is not a function or a copy of one (a field, a result, a global, ...)
	ValueWhyArgs     = "missing_argument"
	ValueWhyNoForm   = "no_ssa_form"
	ValueWhyDepth    = "caller_depth"
)

// ValueLimitDetail is the text of the uncertainty of a call of a function value that rivus gave up
// on because of a limit of its own (nothing is said when ValueLimit is empty).
func (c *Callee) ValueLimitDetail() string {
	switch c.ValueLimit {
	case ValueCandidateLimit:
		return fmt.Sprintf("candidate_limit: the function value may be any of %d functions, more than the %d that rivus keeps; none is followed (the functions are known: this is rivus' limit, not the code's)", c.ValueFound, ValueEnumerateMost)
	case ValuePartial:
		return fmt.Sprintf("partial: the callers that pass the function value were followed only in part (%s); %d functions were found and are followed, others may be called (rivus' limit: the candidates are not known to be all of them)", strings.Join(c.ValueWhy, ", "), c.ValueFound)
	case ValueCallerDepthLimit:
		return fmt.Sprintf("caller_depth_limit: the callers that pass the function value were followed %d calls up and no function was found; the value may be one beyond that (rivus' limit)", ValueCallerDepth)
	}
	return ""
}

// NarrowStats is what the narrowing of the candidates of the calls of Rust closures did: the calls that were
// narrowed (with the candidates before and after, summed), and, for the others, why not.
type NarrowStats struct {
	Narrowed      int `json:"narrowed"`
	CandidatesOld int `json:"candidates_before"`
	CandidatesNew int `json:"candidates_after"`
	// The calls that stayed as they were: the callers of a function may be outside what is read, the
	// receiver comes from something that is not followed, or a limit of rivus was reached.
	OpenCallers   int `json:"open_callers,omitempty"`
	UnknownOrigin int `json:"unknown_origin,omitempty"`
	Limit         int `json:"limit,omitempty"`
}

// BasisClosedWorldEntry is the assumption of a narrowing by the callers of a function: the program has a
// start, and what it can call from outside is nothing that is read, so the callers that are read are all.
const BasisClosedWorldEntry = "closed_world_entry"

// TypeAlias says that the type Name is another name of Target.
type TypeAlias struct {
	Name   TypeID `json:"name"`
	Target TypeID `json:"target"`
}

// TypeCanon knows the aliases of a program and keeps what Canon answered, so that a string of a type is read once: the
// analysis asks about a few thousand strings millions of times. A copy shares both. The zero value has no aliases. Safe to
// call from several goroutines.
type TypeCanon struct{ t *canonTable }

// canonTable is what the copies of one TypeCanon share.
type canonTable struct {
	aliases aliasMap // not written to once the table is made: an answer of memo holds for as long as the table
	memo    sync.Map // string -> string, the answers of Canon
}

// aliasMap maps an alias name to its target.
type aliasMap map[string]string

// NewTypeCanon returns the TypeCanon of aliases, which maps an alias name to its target. It takes the map over: it is not to
// be written to afterwards.
func NewTypeCanon(aliases map[string]string) TypeCanon {
	if len(aliases) == 0 {
		return TypeCanon{}
	}
	return TypeCanon{&canonTable{aliases: aliases}}
}

// With returns the TypeCanon that has the aliases of c and those of more, which wins for a name that both have. c stays as it
// is, and what it answered does not hold in the one returned.
func (c TypeCanon) With(more []TypeAlias) TypeCanon {
	if len(more) == 0 {
		return c
	}
	out := map[string]string{}
	if c.t != nil {
		maps.Copy(out, c.t.aliases)
	}
	for _, a := range more {
		out[string(a.Name)] = string(a.Target)
	}
	return NewTypeCanon(out)
}

// Canon is the type behind the aliases of s.
func (c TypeCanon) Canon(s string) string {
	if c.t == nil {
		return s
	}
	if got, ok := c.t.memo.Load(s); ok {
		return got.(string)
	}
	out := c.t.aliases.canon(s, map[string]bool{})
	c.t.memo.Store(s, out)
	return out
}

// CanonPath is the name behind the aliases of a path: the longest prefix that is an alias is replaced, so a method or a field
// that is named through an alias (`pkg::Alias::method`, Dart's `package:lib/lib.dart#Alias.member`) is named through its target. The
// prefixes end before a `::`, and, in a name that has a `#` (Dart: `<library>#<Type>.<member>`), before a `.` after it: the `.` of
// Go's `pkg.Type.method` and of a library's `lib.dart` are not where a path is cut. A name that has no alias is returned as it is.
func (c TypeCanon) CanonPath(s string) string {
	if c.t == nil {
		return s
	}
	hash := strings.IndexByte(s, '#')
	for end := len(s); end > 0; {
		if t, ok := c.t.aliases[s[:end]]; ok && t != s[:end] {
			return c.Canon(t) + s[end:]
		}
		i := strings.LastIndex(s[:end], "::")
		if hash >= 0 {
			if j := strings.LastIndexByte(s[:end], '.'); j > hash && j > i {
				i = j
			}
		}
		if i < 0 {
			break
		}
		end = i
	}
	return s
}

// canon resolves the aliases in the names of s: the names are what the delimiters of a type leave.
func (m aliasMap) canon(s string, expanding map[string]bool) string {
	var b strings.Builder
	changed := false
	for i := 0; i < len(s); {
		if typeDelim(s[i]) {
			b.WriteByte(s[i])
			i++
			continue
		}
		j := i
		for j < len(s) && !typeDelim(s[j]) {
			j++
		}
		tok := s[i:j]
		if t, ok := m[tok]; ok && t != tok && !expanding[tok] {
			// the target may itself be an alias, or have one in it, however long the chain is; a name that is being
			// resolved is left as it is, which ends a cycle
			expanding[tok] = true
			resolved := m.canon(t, expanding)
			delete(expanding, tok)
			tok = resolved
			changed = true
		}
		b.WriteString(tok)
		i = j
	}
	if !changed {
		return s
	}
	return b.String()
}

// typeDelim reports whether c separates the names in a type written as a string: the prefixes (*, []), the
// brackets of a map, an array and the type arguments, and the parentheses and commas of a function type.
func typeDelim(c byte) bool {
	switch c {
	case '*', '&', '[', ']', '(', ')', ',', ' ', '{', '}', ';':
		return true
	}
	return false
}
