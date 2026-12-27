// Package model loads the declarative YAML rules (sources, sinks,
// sanitizers and propagators) that describe code rivus cannot or should not
// analyse by itself. Built-in rules use exactly the same format as user rules.
//
// Symbols use the go/types FullName format:
//
//	os/exec.Command                      a function
//	(*net/http.Request).FormValue        a method with a pointer receiver
//	(net/url.Values).Get                 a method with a value receiver
//	(io.Writer).Write                    an interface method
package model

// Source kinds.
const (
	KindCallResult = "call_result" // the result of calling Symbol
	KindParamType  = "param_type"  // every parameter whose type is Type, and what is received of that type from a stream (`await for`, `first`)
	KindField      = "field"       // reads of the struct field Field ("pkg.Type.*": any field of the type; FieldSources)
	// KindCallbackParam: the parameters From..To of the function that a call of Symbol is given as its operand
	// Operand (a handler that a router calls: the parameters of the path).
	KindCallbackParam = "callback_param"

	// BoundaryStoredData is a call that moves data between the code and a data
	// store that is not followed.
	BoundaryStoredData = "stored_data"
	KindParam          = "param" // parameters of the function Symbol (an entry point)
)

// Match modes of a symbol.
const (
	MatchExact           = "exact"
	MatchImplementations = "implementations" // an interface method: expands to its implementations
)

// Roles of a rule, as ModelRef.role and Expansion.role say them in the result: what the rule makes of the place it matches. They are in the
// shape of the result (internal/report/schema_shape_test.go). The roles of a site (sites.RoleSource, sites.RoleSink) are the first two.
const (
	RoleSource     = "source"
	RoleSink       = "sink"
	RoleSanitizer  = "sanitizer"
	RolePropagator = "propagator"
)

// Origins of a model: who decided that a rule is right.
const (
	OriginBuiltin = "builtin"
	OriginHuman   = "human"
	OriginLLM     = "llm"
	// OriginGenerated is a row that `make model` expanded from a decision of `adopt_rules:` (adopt.go). It names the decision in `decision:`.
	OriginGenerated = "generated"
)

// Provenance says where a rule comes from. A rule decided by an LLM must say
// when, why and by which model, so that it can be audited and, with
// --deterministic-only, left out.
type Provenance struct {
	Origin       string `yaml:"origin" json:"origin,omitempty"`
	DecidedAt    string `yaml:"decided_at" json:"decided_at,omitempty"`
	Rationale    string `yaml:"rationale" json:"rationale,omitempty"`
	ModelVersion string `yaml:"model_version" json:"model_version,omitempty"`
	// Decision is the id of the decision of `adopt_rules:` that a generated row comes from (origin generated, and only then): one id, or a list of
	// ids when decisions that overlap were merged into the row (sorted, no duplicates).
	Decision DecisionIDs `yaml:"decision,omitempty" json:"decision,omitempty"`
}

// RuleSet is one parsed rule file.
type RuleSet struct {
	Name string `yaml:"ruleset"`
	// ReadImpls says that the propagators of this set are for the methods of traits,
	// which the code of the project also implements (Iterator::next of a type of
	// its own): the model says what the implementations outside the code do, and the
	// code of the project's own implementations is read as well. Off, it is read too, but
	// what an implementation of a sanitizer's method returns is dropped.
	ReadImpls bool `yaml:"read_impls"`
	// ReadImplsOf are functions that are marked as ReadImpls marks the symbols of the propagators, with or without a
	// row of them in this set: layered model files keep the mark where another file's row replaces the one that brought it.
	ReadImplsOf []string `yaml:"-"`
	// SelfFirst says that the positions of the rules of this set count every operand of a call, the receiver
	// first (`arg0`): the models of Rust name the arguments with `self` first. A call through a trait (a
	// dynamic call), whose receiver is not one of its arguments for the engine, is then given the positions
	// the rule means: `from: args` is the receiver and the arguments. The same holds for the positions of
	// sinks, of checks and of the arguments that a source fills (sites.Arg0).
	SelfFirst bool `yaml:"self_first"`
	// Pack, when set, says that this file is the model of one library, loaded when the program uses it (pack.go).
	Pack *Pack `yaml:"pack"`
	// DefaultOrigin is the origin of the rules that do not say their own.
	DefaultOrigin string `yaml:"origin"`
	// The rules.
	Sources     []Source     `yaml:"sources"`
	Sinks       []Sink       `yaml:"sinks"`
	Sanitizers  []Sanitizer  `yaml:"sanitizers"`
	Propagators []Propagator `yaml:"propagators"`
	// Globals say what a package variable holds for the code that reads it.
	Globals []GlobalRule `yaml:"globals"`
	// Runs say which operand a library function runs (RunsRow).
	Runs []RunsRow `yaml:"runs"`
	// Roles say which part of a family of functions a library function plays (RoleRow).
	Roles []RoleRow `yaml:"roles"`
	// ConfigReads are functions that read configuration: files, the
	// environment, flags. When rivus traces a value back to such a call, it
	// stops and says config_read: the value is in the repository's
	// configuration, not in its code.
	ConfigReads []ConfigRead `yaml:"config_reads"`
	// ReplacesBodies makes the propagators of this file that say what a function does stand for its body (ReplacingRow),
	// the code of the project's own included.
	ReplacesBodies bool `yaml:"replaces_bodies,omitempty"`
	// BodyReplaced declares the packages whose code this set stands for: they are not read by the analysis.
	BodyReplaced []BodyReplaced `yaml:"body_replaced_packages"`
	// BodyReplacedTypes declares the types whose methods this set stands for.
	BodyReplacedTypes []BodyReplacedType `yaml:"body_replaced_types"`
	// ReadAnyway and ReadAnywayTypes name the functions, and the types (their methods), whose bodies are read although a row
	// stands for them (Rules.ReadsAnyway). No key of a rule file sets them yet.
	ReadAnyway      []string `yaml:"-"`
	ReadAnywayTypes []string `yaml:"-"`
	// VerifiedVersions record the versions of the packages that the rows were checked against (verified.go). A
	// record only: the analysis does not read it.
	VerifiedVersions []VerifiedVersion `yaml:"verified_versions"`
	// Rejected are the candidates that were looked at and not adopted, with the reason (rejected.go). A record
	// only: the analysis does not read it; `make model` matches the candidates of a package against it.
	Rejected []Rejected `yaml:"rejected"`
	// Deferred are the candidates that could not be decided yet, each with an issue (`ref`) that says why and what is open
	// (rejected.go). A record only: the analysis does not read it; `make model` does not count them as undecided.
	Deferred []Deferred `yaml:"deferred"`
	// AdoptRules are the decisions of bulk adoption (adopt.go). A record only, as Rejected: the analysis does not read it; `make model` expands it.
	AdoptRules []AdoptRule `yaml:"adopt_rules"`
	// Generator, Input, Rules and Decisions are the header of a file of generated rows (the version of the generator, the package and its version, the
	// hash of the rule table and of the decisions it was made from). Records only.
	Generator string `yaml:"generator"`
	Input     string `yaml:"input"`
	Rules     string `yaml:"rules"`
	Decisions string `yaml:"decisions"`

	// Origin is where the rule set came from (file name or "builtin:...").
	Origin string `yaml:"-"`
	// From is the kind of the place the set came from.
	From SetFrom `yaml:"-"`
	// builtin says that ParseBuiltin read the set. Origin is only the name that is shown.
	builtin bool
	// Project is true for a rule file that was found in the directory under analysis
	// (<dir>/.rivus/rules): it is part of the code being analysed, and says what that code wants
	// to have said about itself. The report counts what such a file removes.
	Project bool `yaml:"-"`
	// Removals are what a user's file takes out of what rivus ships.
	Removals Removals `yaml:"-"`
	// SourcesSinksLeftOut is true for a copy made by WithoutSourcesSinks: the report names such a set so.
	SourcesSinksLeftOut bool `yaml:"-"`
}

// Source introduces taint.
type Source struct {
	Provenance `yaml:",inline"`
	Kind       string `yaml:"kind"`
	Symbol     string `yaml:"symbol"` // call_result
	Type       string `yaml:"type"`   // param_type, e.g. "*net/http.Request"
	Field      string `yaml:"field"`  // field, e.g. "net/http.Request.Body"
	// Params are the positions (receiver excluded) of the parameters of the
	// function Symbol that carry taint; Recv adds the receiver. It declares
	// an entry point of a framework: what the framework hands to the code.
	Params []int `yaml:"params"`
	Recv   bool  `yaml:"recv"`
	// SelfFirst is as Sink.SelfFirst: Operand and Out count the receiver as arg0.
	SelfFirst bool `yaml:"-"`
	// Siblings, with kind: param_type, adds the other parameters of the function that takes the type, when their type is a
	// string, as sources with the same labels: what a framework hands to a handler besides the request that it hands in
	// (dart_frog's `onRequest(RequestContext context, String id)`: the segments of the route's path come as strings after the context).
	Siblings bool `yaml:"siblings"`
	// SiblingsFunc, with siblings, says which functions the siblings are added in: a pattern for the symbol of the function, where `*`
	// is any run of characters (dart_frog: "*/routes/*#onRequest", the handler of a route and not a helper that is given the context
	// and a constant). The context itself is a source in every function that takes it. Empty: every function.
	SiblingsFunc SymbolPattern `yaml:"siblings_func"`
	// Out are the argument positions (receiver excluded) that a call_result
	// source fills with the data, by writing through the pointer: the way a
	// database read hands rows back (rows.Scan(&x), db.Find(&users)). The
	// pointee is what is tainted. The result of the call is tainted too, unless
	// the rule says only out.
	Out []int `yaml:"out"`
	// Marker, with kind: param and match: implementations (and no symbol), picks
	// the interfaces that have a method of this name (a glob: for the code
	// protoc-gen-go-grpc writes, "mustEmbedUnimplemented*"), and declares as
	// entry points the implementations of each of their other methods: what the
	// framework hands to them in parameters that are messages is the input. The
	// generated code has to exist when the analysis runs.
	Marker string `yaml:"marker"`
	// Operand, From and To, with kind: callback_param, say which parameters of the function that a call of Symbol
	// is given are the source. Operand is the position of the function among the operands of the call, counted
	// as the rows of calls count them (the receiver is not counted, except in a set with self_first, where it is
	// arg0). From and To are positions among the parameters that the function declares (the first is 0), To
	// included; From defaults to 0, To to the last. The function is found where the call is made (a function
	// literal or a function that is named there, or a local that holds one): a call where it is not found says so
	// (unresolved_callee).
	Operand *int `yaml:"operand"`
	From    *int `yaml:"from"`
	To      *int `yaml:"to"`
	// Extends, with kind: param and no symbol, picks the methods of the
	// subtypes of this type (a type ID, as the extractor writes it) that take a
	// parameter of the type WithParamType, and declares them entry points: what
	// the framework hands to them in the other parameters is the input. It is
	// the marker of the languages that have a class hierarchy in the IR (Dart:
	// the subclasses of grpc's Service, whose handlers take a ServiceCall).
	Extends       string `yaml:"extends"`
	WithParamType string `yaml:"with_param_type"`
	// ExcludeMethods are globs of method names that extends: leaves out (the
	// wrappers the generated code makes around the handlers).
	ExcludeMethods []string `yaml:"exclude_methods"`
	// MarkerCall is the symbol of a function whose call, in the code of the
	// program, says that it serves what the marker is for (grpc.NewServer).
	// When it is called and no interface has the marker, the generated code is
	// probably missing, and the report says so.
	MarkerCall string   `yaml:"marker_call"`
	Labels     []string `yaml:"labels"`
	Match      string   `yaml:"match"`
	// MaxImplementations bounds the expansion of match: implementations.
	MaxImplementations int `yaml:"max_implementations"`
	// BySpecificity, with kind: field, param or param_type, lets the more specific of two rules win: the rule of one
	// field over that of every field of its type (FieldSources), and a rule that names a function over the broad ones
	// for the parameters it names (Overridden). A field or param rule may then have no labels: the place is not a
	// source. With kind: call_result and match: implementations, it keeps the copies out of a function whose own row
	// says it is not a source. A rule file cannot write it: it is for the rules made of model files.
	BySpecificity bool `yaml:"-"`
	// ArgsCountRecv, with BySpecificity and kind: param, says that Params counts the receiver as the first argument
	// (Rust model files).
	ArgsCountRecv bool `yaml:"-"`
	// copied says which rule a param rule was made of, which ranks it (paramrows.go).
	copied paramCopy
}
