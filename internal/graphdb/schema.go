// Package graphdb stores the call graph of a program in one SQLite file, and
// reads it back. The file is a throw-away cache: a
// derived copy that can always be made again, so its format is never migrated
// (a file of another schema version is refused, and the message says to index
// again).
//
// The tables are in layers. The structure layer (files, funcs, callsites,
// edges, sites) is made without running the taint analysis. A taint layer
// (findings, uncertainties) is added later; meta records which layers the
// file has, so that a reader does not take their absence for "no findings".
package graphdb

// SchemaVersion is the version of the tables below (PRAGMA user_version). Any
// change of the tables raises it.
//
// Version 2 added the refs table (where a function is named as a value).
// Version 3 added callsites.implicit_unknown, and the edge kind "implicit".
// Version 4 added callsites.found_callees.
// Version 5 took it out: what the analysis followed a call to in the context of a caller is an edge of the kind "context".
// Version 6 gave each edge its layer, basis and basis_ref, and the meta ir_version, rules_hash and input_hash (the old source_hash).
// Version 7 made the taint layer hold all that a finding of the report holds, so that the report can be made from the file.
// Version 8 added sink_rules (the symbols and categories of the sink rules), so that query -db can tell that a symbol already has a rule.
// Version 9 added finding_guards (the checks on the path of a finding).
// Version 10 added uncertainties.dependency (a note about code of a dependency).
// Version 11 added funcs.end_line and funcs.end_col.
// Version 12 took out findings.llm_influenced, finding_models.decided_at and finding_models.model_version.
// Version 13 added directives (the places that //line directives give).
const SchemaVersion = 13

// SchemaName is the name of the JSON that the graph commands print.
const SchemaName = "rivus.graph/1"

// LayerStructure is the layer of functions, call sites, edges and sites.
const LayerStructure = "structure"

// LayerFlow marks a graph that was written after the taint analysis ("rivus index -flow", "rivus analyze -db"): the calls of function
// values carry what the analysis followed. A graph without it says that those calls were not followed (not that they have no callee).
const LayerFlow = "flow"

// LayerVersions are the versions of the layers this code writes. A layer whose
// version differs from what the reader knows is not trusted.
var LayerVersions = map[string]int{LayerStructure: 6, LayerFlow: 1}

// Kinds of a call site, and of the edges from it. The kind is how the call is written in the source, not how far rivus
// resolved it: how many functions it may reach is the number of candidates (and the callee of each edge). A call through a
// receiver whose class has one candidate is "interface" in Go and in Dart alike.
const (
	KindStatic    = "static"    // the function is named in the call
	KindInterface = "interface" // a call through an interface or a virtual method: the candidates are implementations
	KindValue     = "value"     // a call of a function value
	KindBuiltin   = "builtin"   // a builtin of the language: no function
)

// KindImplicit is the kind of an edge that the call does not write: the function without a body that the call names (of the
// standard library) calls it in its own code, on what it is given (fmt calls String, sort.Search calls the function it is
// given). The call site keeps the kind of the call as it is written.
const KindImplicit = "implicit"

// KindContext is the kind of an edge that only some callers' arguments give: the taint analysis followed a call of a function value to
// the target when a caller passed it (analysis with function values given), and the call's own candidates do not have it. It says the
// target may be called there, in that context, not that every caller reaches it.
const KindContext = "context"

// What an edge stands on: the basis says which part of rivus drew it, and the layer which part of the file it belongs to. The kind
// is how the call is written; the basis is how the callee was found, so it is not a function of the kind alone (a call of a
// function value is "value" in Go, whose values are followed, and "type" in Dart, whose candidates come from the types).
const (
	// BasisSyntax: the code names the callee (static, builtin, a closure called where it is made).
	BasisSyntax = "syntax"
	// BasisType: the candidates are the implementations of a type (an interface or a virtual method, a Dart function value).
	BasisType = "type"
	// BasisValue: the value that is called was followed to the functions it holds (the function values of Go).
	BasisValue = "value"
	// BasisModel: a row of the models says the function the call names runs the target (the edges of kind "implicit": fmt calls
	// String, sort.Search calls the function it is given). It is a basis of its own, not a part of "syntax": the call does not
	// write the target, and the model that says so can be wrong or changed without the code changing. basis_ref is meant to hold
	// the row's ID; the rows have none yet, so it is NULL.
	BasisModel = "model"
	// BasisFlow: the taint analysis followed the call to the target in the context of a caller (kind "context").
	BasisFlow = "flow"
)

// edgeLayerBasis tells the layer and the basis of an edge from its kind (and, for a call of a function value, the language of the
// caller). It is the one place that does, at the write: the readers read the columns.
func edgeLayerBasis(kind string, lang string) (layer, basis string) {
	switch kind {
	case KindContext:
		return LayerFlow, BasisFlow
	case KindImplicit:
		return LayerStructure, BasisModel
	case KindInterface:
		return LayerStructure, BasisType
	case KindValue:
		if lang == "dart" {
			return LayerStructure, BasisType
		}
		return LayerStructure, BasisValue
	}
	return LayerStructure, BasisSyntax // static, builtin
}

// Kinds of a reference (a function named as a value, not called there), and of
// the edge that stands for it in a search.
const (
	// KindRef is the kind of an edge that is a reference, in place of a call.
	KindRef = "ref"
	// RefArg: the function is an argument of a call (m.Get("/x", repo.Activity)).
	RefArg = "arg"
	// RefClosure: a closure made there (a function literal that captures values,
	// a method value).
	RefClosure = "closure"
	// RefOther: stored, returned, or put in a structure.
	RefOther = "other"
)

const createTables = `
CREATE TABLE meta (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
) WITHOUT ROWID;

-- the files the load read (with the hash of the content), and the files that positions name
CREATE TABLE files (
	id     INTEGER PRIMARY KEY,
	path   TEXT NOT NULL UNIQUE,
	sha256 TEXT,
	size   INTEGER,
	kind   TEXT NOT NULL
);

-- the place that a //line directive gives (dir_col is 0 when it gives none) to the code at a line and column of a file: of a
-- position of any table. Only the positions that a directive moves have a row
CREATE TABLE directives (
	file_id  INTEGER NOT NULL REFERENCES files(id),
	line     INTEGER NOT NULL,
	col      INTEGER NOT NULL,
	dir_file TEXT NOT NULL,
	dir_line INTEGER NOT NULL,
	dir_col  INTEGER NOT NULL,
	PRIMARY KEY (file_id, line, col)
) WITHOUT ROWID;

-- every function of the program, and the callees that have no body (has_body = 0)
CREATE TABLE funcs (
	id        INTEGER PRIMARY KEY,
	fid       TEXT NOT NULL UNIQUE,
	symbol    TEXT NOT NULL,
	file_id   INTEGER REFERENCES files(id),
	line      INTEGER NOT NULL,
	col       INTEGER NOT NULL,
	offset    INTEGER NOT NULL,
	end_line  INTEGER NOT NULL, -- 0 (and end_col 0): the end of the function is not known
	end_col   INTEGER NOT NULL, -- just past the last character
	entry     INTEGER NOT NULL,
	init      INTEGER NOT NULL,
	dep       INTEGER NOT NULL,
	exported  INTEGER NOT NULL,
	has_body  INTEGER NOT NULL,
	lang      TEXT NOT NULL,
	body_hash TEXT
);

-- a call: where it is, and how the callee is known
CREATE TABLE callsites (
	id      INTEGER PRIMARY KEY,
	func_id INTEGER NOT NULL REFERENCES funcs(id),
	file_id INTEGER REFERENCES files(id),
	line    INTEGER NOT NULL,
	col     INTEGER NOT NULL,
	offset  INTEGER NOT NULL,
	kind    TEXT NOT NULL,
	callee  TEXT,
	ncand   INTEGER NOT NULL,
	is_go   INTEGER NOT NULL,
	-- 1: the function without a body that the call names may call functions that the edges do not name (implicit_unknown of the callee)
	implicit_unknown INTEGER NOT NULL DEFAULT 0
);

-- a call site and a function it may reach; ncand is the number of candidates of the call site
CREATE TABLE edges (
	callsite_id INTEGER NOT NULL REFERENCES callsites(id),
	from_func   INTEGER NOT NULL REFERENCES funcs(id),
	to_func     INTEGER NOT NULL REFERENCES funcs(id),
	kind        TEXT NOT NULL,
	ncand       INTEGER NOT NULL,
	-- layer: structure or flow. basis: syntax, type, value, model or flow. basis_ref: the ID of the model row that is the basis (NULL: none)
	layer       TEXT NOT NULL,
	basis       TEXT NOT NULL,
	basis_ref   TEXT
);

-- a function named as a value (an argument, a stored function, a closure made there): the owner holds
-- the reference, at the position it is written; via_callee is the function the call that takes it as an
-- argument names (empty for an assignment or a return)
CREATE TABLE refs (
	id          INTEGER PRIMARY KEY,
	owner_func  INTEGER NOT NULL REFERENCES funcs(id),
	file_id     INTEGER REFERENCES files(id),
	line        INTEGER NOT NULL,
	col         INTEGER NOT NULL,
	offset      INTEGER NOT NULL,
	target_func INTEGER NOT NULL REFERENCES funcs(id),
	via_callee  TEXT,
	kind        TEXT NOT NULL
);

-- the places where a source or a sink rule matches (what "rivus sites" lists)
CREATE TABLE sites (
	id          TEXT PRIMARY KEY,
	role        TEXT NOT NULL,
	kind        TEXT NOT NULL,
	func_id     INTEGER REFERENCES funcs(id),
	symbol      TEXT NOT NULL,
	category    TEXT,
	labels      TEXT,
	file_id     INTEGER REFERENCES files(id),
	line        INTEGER NOT NULL,
	col         INTEGER NOT NULL,
	offset      INTEGER NOT NULL,
	callsite_id INTEGER REFERENCES callsites(id),
	callee      TEXT,
	func_name   TEXT NOT NULL,
	snippet     TEXT NOT NULL
) WITHOUT ROWID;

-- the fingerprint of a site: the hashes by the name of the kind of hash
CREATE TABLE site_fingerprints (
	site_id TEXT NOT NULL REFERENCES sites(id),
	name    TEXT NOT NULL,
	hash    TEXT NOT NULL,
	PRIMARY KEY (site_id, name)
) WITHOUT ROWID;

-- the taint layer (findings.go): written after the analysis by WriteFindings, empty before. meta.findings says it was written.
-- a finding: its id is the one of the report (made from its content); the sites are sites.id. seq is the place in the report's list.
CREATE TABLE findings (
	id                  TEXT PRIMARY KEY,
	seq                 INTEGER NOT NULL,
	rule                TEXT NOT NULL,
	source_site         TEXT NOT NULL,
	sink_site           TEXT NOT NULL,
	kind                TEXT NOT NULL,
	severity            TEXT,
	confidence          TEXT NOT NULL,
	path_steps          INTEGER NOT NULL,
	reachability        TEXT NOT NULL,
	reachability_note   TEXT NOT NULL,
	dispatch_widened    INTEGER NOT NULL,
	dispatch_candidates INTEGER NOT NULL,
	other_sources_count INTEGER NOT NULL
) WITHOUT ROWID;

-- the lists of strings of a finding, by name: labels, categories, flat_causes, through_coarsened_scc
CREATE TABLE finding_lists (
	finding_id TEXT NOT NULL REFERENCES findings(id),
	list       TEXT NOT NULL,
	seq        INTEGER NOT NULL,
	value      TEXT NOT NULL,
	PRIMARY KEY (finding_id, list, seq)
) WITHOUT ROWID;

-- the fingerprint of a finding: the hashes by the name of the kind of hash (structural, path, ...)
CREATE TABLE finding_fingerprints (
	finding_id TEXT NOT NULL REFERENCES findings(id),
	name       TEXT NOT NULL,
	hash       TEXT NOT NULL,
	PRIMARY KEY (finding_id, name)
) WITHOUT ROWID;

-- the one row of the run that the taint layer was made from: whether it finished (and why not: run_incomplete_reasons, in
-- order), the revision of the code (NULL outside a git working tree) and the engine's stats as the report holds them (JSON: a
-- record of what the run did, never searched)
CREATE TABLE runs (
	id              INTEGER PRIMARY KEY CHECK (id = 1),
	incomplete      INTEGER NOT NULL,
	target_revision TEXT,
	stats           TEXT NOT NULL
);

CREATE TABLE run_incomplete_reasons (
	seq    INTEGER PRIMARY KEY,
	reason TEXT NOT NULL
);

-- the models that decided something on a path: of the finding (scope "finding": path is 0, seq the place in its list) or of a step
-- (scope "step": path and seq name the step)
CREATE TABLE finding_models (
	finding_id    TEXT NOT NULL REFERENCES findings(id),
	scope         TEXT NOT NULL,
	path          INTEGER NOT NULL,
	seq           INTEGER NOT NULL,
	symbol        TEXT NOT NULL,
	role          TEXT NOT NULL,
	origin        TEXT NOT NULL,
	rationale     TEXT NOT NULL,
	PRIMARY KEY (finding_id, scope, path, seq)
) WITHOUT ROWID;

-- the places on a path where the outcome depends on a value the caller passes (conditional_nodes), with the tracing of the value
-- (provenance: resolved values and the places where the tracing stopped, each with its lists)
CREATE TABLE finding_conditionals (
	finding_id         TEXT NOT NULL REFERENCES findings(id),
	seq                INTEGER NOT NULL,
	function           TEXT NOT NULL,
	file_id            INTEGER REFERENCES files(id),
	line               INTEGER NOT NULL,
	col                INTEGER NOT NULL,
	offset             INTEGER NOT NULL,
	kind               TEXT NOT NULL,
	branch_condition   TEXT NOT NULL,
	derived_from       TEXT NOT NULL,
	has_call_site      INTEGER NOT NULL,
	call_site_file_id  INTEGER REFERENCES files(id),
	call_site_line     INTEGER NOT NULL,
	call_site_col      INTEGER NOT NULL,
	call_site_offset   INTEGER NOT NULL,
	call_site_argument TEXT NOT NULL,
	argument           TEXT NOT NULL,
	resolved           INTEGER NOT NULL,
	function_source    TEXT NOT NULL,
	has_provenance     INTEGER NOT NULL,
	provenance_argument TEXT NOT NULL,
	PRIMARY KEY (finding_id, seq)
) WITHOUT ROWID;

CREATE TABLE finding_conditional_outcomes (
	finding_id TEXT NOT NULL REFERENCES findings(id),
	seq        INTEGER NOT NULL,
	key        TEXT NOT NULL,
	value      TEXT NOT NULL,
	PRIMARY KEY (finding_id, seq, key)
) WITHOUT ROWID;

CREATE TABLE finding_conditional_resolved (
	finding_id TEXT NOT NULL REFERENCES findings(id),
	seq        INTEGER NOT NULL,
	n          INTEGER NOT NULL,
	value      TEXT NOT NULL,
	file_id    INTEGER REFERENCES files(id),
	line       INTEGER NOT NULL,
	col        INTEGER NOT NULL,
	offset     INTEGER NOT NULL,
	certainty  TEXT NOT NULL,
	PRIMARY KEY (finding_id, seq, n)
) WITHOUT ROWID;

CREATE TABLE finding_conditional_unresolved (
	finding_id      TEXT NOT NULL REFERENCES findings(id),
	seq             INTEGER NOT NULL,
	n               INTEGER NOT NULL,
	terminal_kind   TEXT NOT NULL,
	attributable_to TEXT NOT NULL,
	detail          TEXT NOT NULL,
	file_id         INTEGER REFERENCES files(id),
	line            INTEGER NOT NULL,
	col             INTEGER NOT NULL,
	offset          INTEGER NOT NULL,
	snippet         TEXT NOT NULL,
	PRIMARY KEY (finding_id, seq, n)
) WITHOUT ROWID;

-- the chain and the candidates of an unresolved place (list is "chain" or "candidates")
CREATE TABLE finding_conditional_unresolved_lists (
	finding_id TEXT NOT NULL REFERENCES findings(id),
	seq        INTEGER NOT NULL,
	n          INTEGER NOT NULL,
	list       TEXT NOT NULL,
	i          INTEGER NOT NULL,
	value      TEXT NOT NULL,
	PRIMARY KEY (finding_id, seq, n, list, i)
) WITHOUT ROWID;

-- the evidence for a flow through a package variable: the place, who writes it, and how many functions read or write it
CREATE TABLE finding_shared_state (
	finding_id    TEXT NOT NULL REFERENCES findings(id),
	seq           INTEGER NOT NULL,
	place_kind    TEXT NOT NULL,
	place_name    TEXT NOT NULL,
	path          TEXT NOT NULL,
	writers_flow  INTEGER NOT NULL,
	writers_all   INTEGER NOT NULL,
	writers_test  INTEGER NOT NULL,
	readers       INTEGER NOT NULL,
	PRIMARY KEY (finding_id, seq)
) WITHOUT ROWID;

-- the sources that reach the sink of a finding with the same labels as the one the finding shows (the site is sites.id; the
-- finding lists the site without its snippet), and the names of the package variables that the source reached the sink through
CREATE TABLE finding_other_sources (
	finding_id          TEXT NOT NULL REFERENCES findings(id),
	seq                 INTEGER NOT NULL,
	site_id             TEXT NOT NULL REFERENCES sites(id),
	path_steps          INTEGER NOT NULL,
	uncertainties       INTEGER NOT NULL,
	dispatch_widened    INTEGER NOT NULL,
	dispatch_candidates INTEGER NOT NULL,
	reachability        TEXT NOT NULL,
	PRIMARY KEY (finding_id, seq)
) WITHOUT ROWID;

CREATE TABLE finding_other_source_vars (
	finding_id TEXT NOT NULL REFERENCES findings(id),
	seq        INTEGER NOT NULL,
	n          INTEGER NOT NULL,
	name       TEXT NOT NULL,
	PRIMARY KEY (finding_id, seq, n)
) WITHOUT ROWID;

-- the checks of a tainted value on the path that return before the sink (taint.Finding.GuardedBy), in order. check_name is
-- the function whose result the check tests ("" when it tests none).
CREATE TABLE finding_guards (
	finding_id TEXT NOT NULL REFERENCES findings(id),
	seq        INTEGER NOT NULL,
	file_id    INTEGER REFERENCES files(id),
	line       INTEGER NOT NULL,
	col        INTEGER NOT NULL,
	offset     INTEGER NOT NULL,
	snippet    TEXT NOT NULL,
	check_name TEXT NOT NULL,
	PRIMARY KEY (finding_id, seq)
) WITHOUT ROWID;

-- a path of a finding (the paths of a finding are numbered from 0): how many steps were left out of its middle
CREATE TABLE finding_paths (
	finding_id    TEXT NOT NULL REFERENCES findings(id),
	path          INTEGER NOT NULL,
	omitted_steps INTEGER NOT NULL,
	PRIMARY KEY (finding_id, path)
) WITHOUT ROWID;

-- a step of a path of a finding: path is which of its paths, seq the order inside it. callsite_id and to_func name the edge when
-- the step is a hop along one (NULL when the step is not, or the edge is not known)
CREATE TABLE finding_steps (
	finding_id  TEXT NOT NULL REFERENCES findings(id),
	path        INTEGER NOT NULL,
	seq         INTEGER NOT NULL,
	kind        TEXT NOT NULL,
	func        TEXT NOT NULL,
	file_id     INTEGER REFERENCES files(id),
	line        INTEGER NOT NULL,
	col         INTEGER NOT NULL,
	descr       TEXT NOT NULL,
	callsite_id INTEGER REFERENCES callsites(id),
	to_func     INTEGER REFERENCES funcs(id),
	offset      INTEGER NOT NULL,
	snippet     TEXT NOT NULL,
	flat        TEXT NOT NULL,
	PRIMARY KEY (finding_id, path, seq)
) WITHOUT ROWID;

-- what rivus could not resolve (a note). place says where it is: "report" (listed by the report alone), "finding" (on the path of
-- finding_id: its uncertainties), "finding_reference" (its reference_notes), "step" and "step_reference" (the notes of the step
-- seq of path of the finding). The notes of a place are in the order of id.
CREATE TABLE uncertainties (
	id             INTEGER PRIMARY KEY,
	place          TEXT NOT NULL,
	finding_id     TEXT REFERENCES findings(id),
	path           INTEGER NOT NULL,
	seq            INTEGER NOT NULL,
	kind           TEXT NOT NULL,
	attributable   TEXT NOT NULL,
	func           TEXT,
	file_id        INTEGER REFERENCES files(id),
	line           INTEGER NOT NULL,
	col            INTEGER NOT NULL,
	offset         INTEGER NOT NULL,
	callsite_id    INTEGER REFERENCES callsites(id),
	descr          TEXT NOT NULL,
	symbol         TEXT NOT NULL,
	snippet        TEXT NOT NULL,
	narrowed_from  INTEGER NOT NULL,
	basis          TEXT NOT NULL,
	recv_type      TEXT,
	recv_class     TEXT,
	scc_id         TEXT,
	scc_packages_count INTEGER,
	scc_functions_group INTEGER,
	scc_functions_dependencies INTEGER,
	dependency     INTEGER NOT NULL
);

CREATE TABLE uncertainty_candidates (
	uncertainty_id INTEGER NOT NULL REFERENCES uncertainties(id),
	seq            INTEGER NOT NULL,
	candidate      TEXT NOT NULL,
	PRIMARY KEY (uncertainty_id, seq)
) WITHOUT ROWID;

-- the operands of a call that has no model (the receiver is recv_type and recv_class of the note)
CREATE TABLE uncertainty_operands (
	uncertainty_id INTEGER NOT NULL REFERENCES uncertainties(id),
	seq            INTEGER NOT NULL,
	type           TEXT NOT NULL,
	class          TEXT NOT NULL,
	PRIMARY KEY (uncertainty_id, seq)
) WITHOUT ROWID;

CREATE TABLE uncertainty_scc_packages (
	uncertainty_id INTEGER NOT NULL REFERENCES uncertainties(id),
	seq            INTEGER NOT NULL,
	package        TEXT NOT NULL,
	PRIMARY KEY (uncertainty_id, seq)
) WITHOUT ROWID;

-- the sink rules of the analysis that wrote the file: a symbol that a rule makes a sink, and the category of the rule. A rule that
-- matches no call has its row too, so that a query of the file can tell that the symbol already has a rule (SinkRuleCategories in sink_rules.go; query -db makes the note from it)
CREATE TABLE sink_rules (
	symbol   TEXT NOT NULL,
	category TEXT NOT NULL,
	PRIMARY KEY (symbol, category)
) WITHOUT ROWID;

-- the places a closure was made that an edge was followed with, written after the taint analysis (edgecontexts.go): for the call that
-- the analysis recorded as applying a closure (sg.Instr.AppliedBy of its make_closure), the edge of that call to the closure has
-- one row for each refs row of the kind closure that is a place the closure is made. Only the graph written after the analysis has
-- rows; a closure applied where it is made, or by a model, has none. ref_id is a refs row
CREATE TABLE edge_contexts (
	edge_id INTEGER NOT NULL,
	ref_id  INTEGER NOT NULL REFERENCES refs(id),
	PRIMARY KEY (edge_id, ref_id)
) WITHOUT ROWID;
`

const createIndexes = `
CREATE INDEX funcs_symbol    ON funcs(symbol);
CREATE INDEX funcs_pos       ON funcs(file_id, line);
CREATE INDEX callsites_pos   ON callsites(file_id, line, col);
CREATE INDEX callsites_func  ON callsites(func_id);
-- partial, so that the queries of these two kinds of call do not read every call site. SQLite uses one only for a query
-- whose WHERE has the terms of the index's WHERE, written the same way (TestCallQueriesUseTheirIndexes)
CREATE INDEX callsites_iface  ON callsites(callee) WHERE kind='interface';
CREATE INDEX callsites_nocand ON callsites(func_id) WHERE ncand=0 AND kind IN ('interface','value');
CREATE INDEX edges_callsite  ON edges(callsite_id);
CREATE INDEX edges_from      ON edges(from_func);
CREATE INDEX edges_to        ON edges(to_func);
CREATE INDEX refs_target     ON refs(target_func);
CREATE INDEX refs_owner      ON refs(owner_func);
CREATE INDEX sites_pos       ON sites(file_id, line);
CREATE INDEX sites_func      ON sites(func_id);
CREATE INDEX sites_symbol    ON sites(symbol);
CREATE INDEX sites_callsite  ON sites(callsite_id);
CREATE INDEX directives_given ON directives(dir_file, dir_line);
`
