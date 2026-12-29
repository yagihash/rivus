package modelfile

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/model"
)

// effect is what becomes of a key that a user writes.
type effect string

const (
	takes   effect = "takes effect" // the rule sets of the run differ
	refused effect = "refused"      // an error
	told    effect = "told"         // the rule sets are the same, and the run warns of the line of the item that has the key
	// note is a key that a user writes for whoever reads the file: neither differs, by design, and
	// skills/rivus-usage/references/rules.md says so. A key that drops what the user asks for is not one, and no row can
	// say that it does.
	note effect = "note"
)

// keyRow is one row of the table: the user's file with `§` written as off, and as on. The two differ in the key alone, or
// in its value, so that what differs in the run is what the key does.
type keyRow struct {
	place, key string // where the key is written (see keyPlaces), and the key
	file       string // the user's file
	off, on    string
	want       effect
	code       Code // of refused
}

// The bundled files that every row of the table is layered with.
const (
	keyBaseModel = `model: rivus/go/base
language: go
entries:
- function: a.B
  moves: [{from: arg0, to: result}]
- function: a.S
  value_from: [{label: http.request, at: result}]
- function: a.E
  moves: [{from: arg0, to: result}]
  adds_check: [{label: url.percent_encoded, at: result}]
- function: a.H
  moves: [{from: arg0, to: result}]
  adds_check: [{label: html.escaped, at: result}]
- function: a.Q
  used_as: [{label: sql.statement, at: arg0}]
`
	keyBaseRules = `rules:
- rule: sql
  pairs:
  - {pair: input, value_from: {any_except: [file.content]}, used_as: [{label: sql.statement}]}
`
)

const (
	km = "model: c/d\nlanguage: go\n"
	ke = km + "entries:\n"
	// a function row, then the line that the row of the table writes
	kf = ke + "- function: a.F\n  "
	// a row that moves a value, for what stands on a move
	kmv  = ke + "- function: a.F\n  moves: [{from: arg0, to: result}]\n  "
	kr   = "rules:\n"
	kmem = "\"mustEmbed*\""
	// a use of a rule of the user's own, so that a change of the rule shows in a sink
	kuse  = "used_as: [{function: a.F, at: arg0}]"
	kfrom = "value_from: {any_except: [file.content]}"
	kpair = "- rule: mine\n  pairs:\n  - {pair: p, " + kfrom + ", " + kuse + "}\n"
)

// keyTable says of every key that a user's model or rule file can write whether it takes effect. A key that is added to
// the reader has to be added here (TestKeyTableIsWhole).
var keyTable = []keyRow{
	// A model file.
	{"", "model", km + "entries:\n- function: a.F\n  moves: none\n", "", "", takes, ""},
	{"", "language", "model: c/d\nlanguage: §\nentries:\n- function: a.F\n  moves: none\n", "go", "rust", takes, ""},
	{"", "entries", km + "§", "entries: []\n", "entries:\n- function: a.F\n  moves: none\n", takes, ""},
	{"", "library", km + "§entries: []\n", "", "library: {module: a}\n", told, ""},
	{"", "labels", km + "§entries:\n- function: a.F\n  value_from: [{label: c/source.x, at: result}]\n", "", "labels: {value_from: [{name: c/source.x, means: m}]}\n", takes, ""},
	{"", "bodies", km + "library: {module: a}\n§entries: []\n", "", "bodies: {default: replaced_by_rows}\n", takes, ""},
	{"", "checked", km + "§entries: []\n", "", "checked: []\n", refused, CodeBundledOnly},
	{"", "facts", km + "§entries: []\n", "", "facts: []\n", refused, CodeBundledOnly},
	{"", "record_only", km + "§entries: []\n", "", "record_only: {}\n", refused, CodeBundledOnly},
	{"", "read_impls", km + "§entries: []\n", "", "read_impls: true\n", refused, CodeBundledOnly},
	{"library", "module", km + "library: {module: §}\nbodies: {default: replaced_by_rows}\nentries: []\n", "a", "b", takes, ""},
	// Without bodies.default a user's library says nothing: only a bundled file is loaded by it.
	{"library", "modules", km + "library: {modules: [§]}\nentries: []\n", "a", "b", told, ""},
	{"labels", "value_from", km + "labels: {§}\nentries:\n- function: a.F\n  value_from: [{label: c/source.x, at: result}]\n", "", "value_from: [{name: c/source.x, means: m}]", takes, ""},
	{"labels", "checks", km + "labels: {§}\nentries:\n- function: a.F\n  moves: [{from: arg0, to: result}]\n  adds_check: [{label: c/check.x, at: result}]\n", "", "checks: [{name: c/check.x, means: m}]", takes, ""},
	{"labels", "used_as", km + "labels: {§}\nentries:\n- function: a.F\n  used_as: [{label: c/use.x, at: arg0}]\n", "", "used_as: [{name: c/use.x, means: m}]", takes, ""},
	{"labels.value_from", "name", km + "labels: {value_from: [{name: §, means: m}]}\nentries:\n- function: a.F\n  value_from: [{label: c/source.x, at: result}]\n", "c/source.y", "c/source.x", takes, ""},
	// For the people who read the file: no output shows it.
	{"labels.value_from", "means", km + "labels: {value_from: [{name: c/source.x, means: §}]}\nentries:\n- function: a.F\n  value_from: [{label: c/source.x, at: result}]\n", "m", "other", note, ""},

	{"labels.checks", "name", km + "labels: {checks: [{name: §, means: m}]}\nentries:\n- function: a.F\n  moves: [{from: arg0, to: result}]\n  adds_check: [{label: c/check.x, at: result}]\n", "c/check.y", "c/check.x", takes, ""},
	{"labels.checks", "means", km + "labels: {checks: [{name: c/check.x, means: §}]}\nentries: []\n", "m", "other", note, ""},
	{"labels.used_as", "name", km + "labels: {used_as: [{name: §, means: m}]}\nentries:\n- function: a.F\n  used_as: [{label: c/use.x, at: arg0}]\n", "c/use.y", "c/use.x", takes, ""},
	{"labels.used_as", "means", km + "labels: {used_as: [{name: c/use.x, means: §}]}\nentries: []\n", "m", "other", note, ""},

	// bodies
	{"bodies", "default", km + "library: {module: a}\nbodies: {default: §}\nentries: []\n", "replaced_by_rows", "read", takes, ""},
	{"bodies", "reason", km + "library: {module: a}\nbodies: {default: replaced_by_rows§}\nentries: []\n", "", ", reason: why", takes, ""},
	{"bodies", "reason", km + "bodies: {§}\nentries: []\n", "", "reason: why", told, ""},
	{"bodies", "packages", km + "library: {module: a}\nbodies: {default: replaced_by_rows§}\nentries: []\n", "", ", packages: [a/x]", takes, ""},
	{"bodies", "read_anyway", kmv + "\nbodies: {§}\n", "", "read_anyway: [{function: a.F}]", takes, ""},
	// A function that has no row, and is under nothing that is replaced.
	{"bodies", "read_anyway", km + "bodies: {§}\nentries: []\n", "", "read_anyway: [{function: a.F}]", told, ""},
	{"bodies", "replaced_by_rows", kmv + "\nbodies: {§}\n", "", "replaced_by_rows: [{function: a.F}]", takes, ""},
	{"bodies.replaced_by_rows", "function", kmv + "\nbodies: {replaced_by_rows: [{function: §}]}\n", "a.F", "a.G", refused, CodeNoCurrentForm},
	{"bodies.replaced_by_rows", "type", km + "bodies: {replaced_by_rows: [{type: §}]}\nentries: []\n", "a.T", "a.U", takes, ""},

	{"bodies.read_anyway", "function", km + "library: {module: a}\nbodies: {default: replaced_by_rows, read_anyway: [{function: §}]}\nentries:\n- function: a.F\n  moves: [{from: arg0, to: result}]\n", "a.G", "a.F", takes, ""},
	{"bodies.read_anyway", "type", km + "bodies: {read_anyway: [{type: §}]}\nentries: []\n", "a.T", "a.U", told, ""},

	// entries: what names the row
	{"function", "function", kf + "moves: none\n- function: §\n  moves: none\n", "a.G", "a.H", takes, ""},
	{"type", "type", ke + "- type: §\n  value_from: [{label: http.request, as: parameter}]\n", "a.T", "a.U", takes, ""},
	{"field", "field", ke + "- field: §\n  value_from: [{label: http.request}]\n", "a.T.F", "a.T.G", takes, ""},
	{"marker", "marker", ke + "- marker: §\n  value_from: [{label: http.request, as: parameter}]\n", "mustA*", "mustB*", takes, ""},
	// Two marker rows that match the same methods both hold: neither wins over the other.
	{"marker", "marker", ke + "- marker: \"mustA*\"\n  value_from: [{label: http.request, as: parameter}]\n§", "", "- marker: \"must*\"\n  value_from: [{label: file.content, as: parameter}]\n", takes, ""},
	{"extend", "extend", ke + "- extend: §\n  add: {moves: [{from: arg1, to: result}]}\n", "a.B", "a.S", takes, ""},
	{"cancel", "cancel", ke + "- cancel: §\n", "a.B", "a.S", takes, ""},
	{"extend", "add", ke + "- extend: a.B\n  add: {§}\n", "moves: [{from: arg1, to: result}]", "moves: [{from: arg2, to: result}]", takes, ""},
	// an extend that adds what is there
	{"extend", "add", ke + "- cancel: a.S\n§", "", "- extend: a.B\n  add: {moves: [{from: arg0, to: result}]}\n", told, ""},

	{"type", "value_from", ke + "- type: a.T\n  value_from: [§]\n", "{label: http.request, as: parameter}", "{label: file.content, as: parameter}", takes, ""},
	{"field", "value_from", ke + "- field: a.T.F\n  value_from: §\n", "[{label: http.request}]", "none", takes, ""},
	{"function", "reads_config", kf + "moves: none\n  §", "", "reads_config: true", takes, ""},
	{"extend", "reads_config", ke + "- extend: a.B\n  add: {moves: [{from: arg1, to: result}]}\n  §", "", "reads_config: true", refused, CodeUnknownField},
	{"function", "value_from", kf + "moves: none\n  §", "", "value_from: none", takes, ""},
	{"marker", "value_from", ke + "- marker: " + kmem + "\n  value_from: [§]\n", "{label: http.request, as: parameter}", "{label: file.content, as: parameter}", takes, ""},
	{"extend.add", "value_from", ke + "- extend: a.S\n  add: {value_from: [§]}\n", "{label: http.request, at: result}", "{label: file.content, at: result}", takes, ""},

	// entries: who says so, and why
	{"function", "rationale", kf + "moves: none\n  §", "", "rationale: why", takes, ""},
	{"function", "decision", kf + "moves: none\n  §", "", "decision: d1", refused, CodeBundledOnly},
	{"type", "rationale", ke + "- type: a.T\n  value_from: [{label: http.request, as: parameter}]\n  §", "", "rationale: why", takes, ""},
	{"type", "decision", ke + "- type: a.T\n  value_from: [{label: http.request, as: parameter}]\n  §", "", "decision: d1", refused, CodeBundledOnly},
	{"field", "used_as", ke + "- field: a.T.F\n  value_from: [{label: http.request}]\n  §", "", "used_as: [{label: sql.statement, at: value}]", takes, ""},
	{"field.used_as", "label", ke + "- field: a.T.F\n  used_as: [{label: §, at: value}]\n", "url.request_target", "sql.statement", takes, ""},
	{"field.used_as", "at", ke + "- field: a.T.F\n  used_as: [{label: sql.statement, at: §}]\n", "value", "arg0", refused, CodePosition},
	{"field.used_as", "on", ke + "- field: a.T.F\n  used_as: [{label: sql.statement, at: arg0§}]\n", "", ", on: return", takes, ""},
	{"field", "rationale", ke + "- field: a.T.F\n  value_from: [{label: http.request}]\n  §", "", "rationale: why", takes, ""},
	{"field", "decision", ke + "- field: a.T.F\n  value_from: [{label: http.request}]\n  §", "", "decision: d1", refused, CodeBundledOnly},
	{"marker", "rationale", ke + "- marker: " + kmem + "\n  value_from: [{label: http.request, as: parameter}]\n  §", "", "rationale: why", takes, ""},
	{"marker", "decision", ke + "- marker: " + kmem + "\n  value_from: [{label: http.request, as: parameter}]\n  §", "", "decision: d1", refused, CodeBundledOnly},
	{"extend", "rationale", ke + "- extend: a.B\n  add: {moves: [{from: arg1, to: result}]}\n  §", "", "rationale: why", note, ""},
	{"extend", "decision", ke + "- extend: a.B\n  add: {moves: [{from: arg1, to: result}]}\n  §", "", "decision: d1", refused, CodeBundledOnly},
	{"extend", "decision", ke + "- extend: a.B\n  add: {moves: [{from: arg0, to: result}]}\n  §", "", "decision: d1", refused, CodeBundledOnly},
	{"cancel", "rationale", ke + "- cancel: a.B\n  §", "", "rationale: why", note, ""},
	{"cancel", "decision", ke + "- cancel: a.B\n  §", "", "decision: d1", refused, CodeBundledOnly},
	{"function", "origin", kf + "moves: none\n  §", "", "origin: human", refused, CodeUnknownField},
	{"function", "decided_at", kf + "moves: none\n  §", "", "decided_at: x", refused, CodeUnknownField},
	{"function", "model_version", kf + "moves: none\n  §", "", "model_version: x", refused, CodeUnknownField},
	{"function", "function_pattern", ke + "- {§: a.*, moves: none}\n", "function", "function_pattern", refused, CodePositionUnimplemented},

	// a function row
	// the program's function has another type than the one written (run), so the entry is left out
	{"function", "signature", kmv + "§", "", "signature: func(bool)", takes, ""},
	{"extend", "signature", ke + "- extend: a.B\n  add: {moves: [{from: arg1, to: result}]}\n  §", "", "signature: func(int) int", refused, CodeUnknownField},
	{"function", "match", ke + "- function: (a.I).M\n  moves: none\n  §", "", "match: implementations", takes, ""},
	{"function", "value_from", kf + "moves: none\n  §", "", "value_from: [{label: http.request, at: result}]", takes, ""},
	{"function", "moves", kf + "value_from: [{label: http.request, at: result}]\n  §", "", "moves: none", takes, ""},
	{"function", "used_as", kf + "moves: none\n  §", "", "used_as: [{label: sql.statement, at: arg0}]", takes, ""},
	{"function", "adds_check", kmv + "§", "", "adds_check: [{label: url.percent_encoded, at: result}]", takes, ""},
	{"function", "removes_check", kmv + "§", "", "removes_check: [{label: url.percent_encoded, at: result}]", refused, CodeNoCurrentForm},
	{"function", "numeric_moves", kmv + "§", "", "numeric_moves: [{from: arg1, to: result}]", takes, ""},
	{"function", "reorders", kmv + "§", "", "reorders: true", takes, ""},
	{"function", "shared_fields", kmv + "§", "", "shared_fields: [0, 1]", takes, ""},
	{"function", "callbacks", kf + "moves: none\n  §", "", "callbacks: [{function_at: arg0, value_from: [{label: http.request, at: arg0}]}]", takes, ""},
	{"function", "calls", kf + "moves: none\n  §", "", "calls: [{function_at: arg0}]", takes, ""},

	// value_from
	{"function.value_from", "label", kf + "value_from: [{label: §, at: result}]\n", "http.request", "file.content", takes, ""},
	{"function.value_from", "at", kf + "value_from: [{label: http.request, at: §}]\n", "result", "arg0", takes, ""},
	{"function.value_from", "as", kf + "value_from: [{label: http.request, at: arg0§}]\n", "", ", as: parameter", takes, ""},
	// The mark of a call that reads stored data is put on the function, wherever `at` says the value is.
	{"function.value_from", "at", kmv + "value_from: [{label: store.read, at: §}]\n", "result", "arg1", note, ""},
	{"function.value_from", "store", kmv + "value_from: [{label: store.read, at: result§}]\n", "", ", store: {name: n, key: {fixed: k}}", refused, CodeNoCurrentForm},
	{"function.value_from", "already_checked", kf + "value_from: [{label: http.request, at: result§}]\n", "", ", already_checked: [{label: url.percent_encoded, guaranteed_by: g}]", takes, ""},
	{"extend.add.value_from", "already_checked", ke + "- extend: a.S\n  add: {value_from: [{label: file.content, at: result§}]}\n", "", ", already_checked: [{label: url.percent_encoded, guaranteed_by: g}]", takes, ""},
	{"function.callbacks.value_from", "already_checked", kf + "moves: none\n  callbacks: [{function_at: arg0, value_from: [{label: http.request, at: arg0§}]}]\n", "", ", already_checked: [{label: url.percent_encoded, guaranteed_by: g}]", takes, ""},
	{"function.value_from.already_checked", "label", kf + "value_from: [{label: http.request, at: result, already_checked: [{label: §, guaranteed_by: g}]}]\n", "url.percent_encoded", "html.escaped", takes, ""},
	// For the people who read the file: no output shows it.
	{"function.value_from.already_checked", "guaranteed_by", kf + "value_from: [{label: http.request, at: result, already_checked: [{label: url.percent_encoded, guaranteed_by: §}]}]\n", "g", "h", takes, ""},
	{"type.value_from.already_checked", "label", ke + "- type: a.T\n  value_from: [{label: http.request, as: parameter, already_checked: [{label: §, guaranteed_by: g}]}]\n", "url.percent_encoded", "html.escaped", takes, ""},
	{"type.value_from.already_checked", "guaranteed_by", ke + "- type: a.T\n  value_from: [{label: http.request, as: parameter, already_checked: [{label: url.percent_encoded, guaranteed_by: §}]}]\n", "g", "h", takes, ""},
	{"field.value_from.already_checked", "label", ke + "- field: a.T.F\n  value_from: [{label: http.request, already_checked: [{label: §, guaranteed_by: g}]}]\n", "url.percent_encoded", "html.escaped", takes, ""},
	{"field.value_from.already_checked", "guaranteed_by", ke + "- field: a.T.F\n  value_from: [{label: http.request, already_checked: [{label: url.percent_encoded, guaranteed_by: §}]}]\n", "g", "h", takes, ""},
	{"marker.value_from.already_checked", "label", ke + "- marker: " + kmem + "\n  value_from: [{label: http.request, as: parameter, already_checked: [{label: §, guaranteed_by: g}]}]\n", "url.percent_encoded", "html.escaped", takes, ""},
	{"marker.value_from.already_checked", "guaranteed_by", ke + "- marker: " + kmem + "\n  value_from: [{label: http.request, as: parameter, already_checked: [{label: url.percent_encoded, guaranteed_by: §}]}]\n", "g", "h", takes, ""},
	{"extend.add.value_from.already_checked", "label", ke + "- extend: a.S\n  add: {value_from: [{label: file.content, at: result, already_checked: [{label: §, guaranteed_by: g}]}]}\n", "url.percent_encoded", "html.escaped", takes, ""},
	{"extend.add.value_from.already_checked", "guaranteed_by", ke + "- extend: a.S\n  add: {value_from: [{label: file.content, at: result, already_checked: [{label: url.percent_encoded, guaranteed_by: §}]}]}\n", "g", "h", takes, ""},
	{"function.callbacks.value_from.already_checked", "label", kf + "moves: none\n  callbacks: [{function_at: arg0, value_from: [{label: http.request, at: arg0, already_checked: [{label: §, guaranteed_by: g}]}]}]\n", "url.percent_encoded", "html.escaped", takes, ""},
	{"function.callbacks.value_from.already_checked", "guaranteed_by", kf + "moves: none\n  callbacks: [{function_at: arg0, value_from: [{label: http.request, at: arg0, already_checked: [{label: url.percent_encoded, guaranteed_by: §}]}]}]\n", "g", "h", takes, ""},
	{"function.value_from.store", "name", kmv + "value_from: [{label: store.read, at: result, store: {name: §, key: {fixed: k}}}]\n", "n", "o", refused, CodeNoCurrentForm},
	{"function.value_from.store", "key", kmv + "value_from: [{label: store.read, at: result, store: {name: n§}}]\n", "", ", key: {fixed: k}", refused, CodeNoCurrentForm},
	{"function.value_from.store.key", "fixed", kmv + "value_from: [{label: store.read, at: result, store: {name: n, key: {fixed: §}}}]\n", "k", "l", refused, CodeNoCurrentForm},
	{"function.value_from.store.key", "type_of_value", kmv + "value_from: [{label: store.read, at: result, store: {name: n, key: {type_of_value: §}}}]\n", "k", "l", refused, CodeNoCurrentForm},
	{"function.value_from.store.key", "from_names", kmv + "value_from: [{label: store.read, at: result, store: {name: n, key: {from_names: §}}}]\n", "k", "l", refused, CodeNoCurrentForm},
	{"function.value_from.store.key", "constant_argument", kmv + "value_from: [{label: store.read, at: result, store: {name: n, key: {constant_argument: §}}}]\n", "arg0", "arg1", refused, CodeNoCurrentForm},
	{"function.value_from.store.key", "prefix", kmv + "value_from: [{label: store.read, at: result, store: {name: n, key: {constant_argument: arg0§}}}]\n", "", ", prefix: true", refused, CodeNoCurrentForm},
	{"type.value_from", "already_checked", ke + "- type: a.T\n  value_from: [{label: http.request, as: parameter§}]\n", "", ", already_checked: [{label: url.percent_encoded, guaranteed_by: g}]", takes, ""},
	{"type.value_from", "label", ke + "- type: a.T\n  value_from: [{label: §, as: parameter}]\n", "http.request", "file.content", takes, ""},
	{"type.value_from", "as", ke + "- type: a.T\n  value_from: [{label: http.request, as: §, with_param_type: a.P}]\n", "subtype_parameter", "parameter", refused, CodeKeyConflict},
	{"type.value_from", "siblings", ke + "- type: a.T\n  value_from: [{label: http.request, as: parameter§}]\n", "", ", siblings: true", takes, ""},
	{"type.value_from", "siblings_func", ke + "- type: a.T\n  value_from: [{label: http.request, as: parameter, siblings: true§}]\n", "", ", siblings_func: a.*", takes, ""},
	{"type.value_from", "empty_when_received", ke + "- type: a.T\n  value_from: [{label: http.request, as: parameter§}]\n", "", ", empty_when_received: [A.B]", takes, ""},
	{"type.value_from", "with_param_type", ke + "- type: a.T\n  value_from: [{label: http.request, as: subtype_parameter, with_param_type: §}]\n", "a.P", "a.Q", takes, ""},
	{"type.value_from", "exclude_methods", ke + "- type: a.T\n  value_from: [{label: http.request, as: subtype_parameter, with_param_type: a.P§}]\n", "", ", exclude_methods: [X*]", takes, ""},
	{"type.value_from", "marker_call", ke + "- type: a.T\n  value_from: [{label: http.request, as: subtype_parameter, with_param_type: a.P§}]\n", "", ", marker_call: a.New", takes, ""},
	{"field.value_from", "already_checked", ke + "- field: a.T.F\n  value_from: [{label: http.request§}]\n", "", ", already_checked: [{label: url.percent_encoded, guaranteed_by: g}]", takes, ""},
	{"field.value_from", "label", ke + "- field: a.T.F\n  value_from: [{label: §}]\n", "http.request", "file.content", takes, ""},
	{"marker.value_from", "already_checked", ke + "- marker: " + kmem + "\n  value_from: [{label: http.request, as: parameter§}]\n", "", ", already_checked: [{label: url.percent_encoded, guaranteed_by: g}]", takes, ""},
	{"marker.value_from", "label", ke + "- marker: " + kmem + "\n  value_from: [{label: §, as: parameter}]\n", "http.request", "file.content", takes, ""},
	{"marker.value_from", "as", ke + "- marker: " + kmem + "\n  value_from: [{label: http.request§}]\n", ", as: parameter", "", refused, CodeMissingField},
	{"marker.value_from", "marker_call", ke + "- marker: " + kmem + "\n  value_from: [{label: http.request, as: parameter§}]\n", "", ", marker_call: a.New", takes, ""},
	{"extend.add.value_from", "label", ke + "- extend: a.S\n  add: {value_from: [{label: §, at: result}]}\n", "http.request", "file.content", takes, ""},
	{"extend.add.value_from", "at", ke + "- extend: a.S\n  add: {value_from: [{label: file.content, at: §}]}\n", "result", "arg0", refused, CodeNoCurrentForm},
	{"extend.add.value_from", "as", ke + "- extend: a.S\n  add: {value_from: [{label: http.request, at: arg0§}]}\n", "", ", as: parameter", takes, ""},
	{"extend.add.value_from", "marker_call", ke + "- extend: a.S\n  add: {value_from: [{label: http.request, at: result§}]}\n", "", ", marker_call: a.New", refused, CodeUnknownField},

	// adds_check
	{"function.adds_check", "label", kmv + "adds_check: [{label: §, at: result}]\n", "url.percent_encoded", "html.escaped", takes, ""},
	{"function.adds_check", "at", kf + "moves: [{from: arg0, to: result0}, {from: arg1, to: result1}]\n  adds_check: [{label: html.escaped, at: §}]\n", "result0", "result1", takes, ""},
	{"function.adds_check", "at", kf + "moves: [{from: arg0, to: vararg1}]\n  adds_check: [{label: html.escaped, at: §}]\n", "vararg1", "vararg2", refused, CodeNoCurrentForm},
	{"function.adds_check", "caveat", kmv + "adds_check: [{label: html.escaped, at: result§}]\n", "", ", caveat: {when_used_as: [\"html.*\"], says: s}", takes, ""},
	{"function.adds_check", "only_on_values_from", kmv + "adds_check: [{label: html.escaped, at: result§}]\n", "", ", only_on_values_from: [file.content]", takes, ""},
	{"function.adds_check.caveat", "when_used_as", kmv + "adds_check: [{label: html.escaped, at: result, caveat: {when_used_as: [§], says: s}}]\n", "\"html.*\"", "sql.statement", refused, CodeNoCurrentForm},
	{"function.adds_check.caveat", "says", kmv + "adds_check: [{label: html.escaped, at: result, caveat: {when_used_as: [\"html.*\"], says: §}}]\n", "s", "t", takes, ""},
	{"function.adds_check.caveat", "confirm", kmv + "adds_check: [{label: html.escaped, at: result, caveat: {when_used_as: [\"html.*\"], says: s§}}]\n", "", ", confirm: c", takes, ""},
	{"function.removes_check", "label", kmv + "removes_check: [{label: §, at: result}]\n", "url.percent_encoded", "html.escaped", refused, CodeNoCurrentForm},
	{"function.removes_check", "at", kmv + "removes_check: [{label: html.escaped, at: §}]\n", "result", "arg1", refused, CodeNoCurrentForm},

	{"function.removes_check", "caveat", kmv + "removes_check: [{label: html.escaped, at: result§}]\n", "", ", caveat: {when_used_as: [\"html.*\"], says: s}", refused, CodeNoCurrentForm},
	{"function.removes_check", "only_on_values_from", kmv + "removes_check: [{label: html.escaped, at: result§}]\n", "", ", only_on_values_from: [file.content]", refused, CodeNoCurrentForm},

	{"function.removes_check.caveat", "when_used_as", kmv + "removes_check: [{label: html.escaped, at: result, caveat: {when_used_as: [§], says: s}}]\n", "\"html.*\"", "sql.statement", refused, CodeNoCurrentForm},
	{"function.removes_check.caveat", "says", kmv + "removes_check: [{label: html.escaped, at: result, caveat: {when_used_as: [\"html.*\"], says: §}}]\n", "s", "t", refused, CodeNoCurrentForm},
	{"function.removes_check.caveat", "confirm", kmv + "removes_check: [{label: html.escaped, at: result, caveat: {when_used_as: [\"html.*\"], says: s§}}]\n", "", ", confirm: c", refused, CodeNoCurrentForm},

	// used_as
	{"function.used_as", "label", kf + "used_as: [{label: §, at: arg0}]\n", "sql.statement", "file.path", takes, ""},
	// Neither has a rule: the run warns of the label, and names it.
	{"function.used_as", "label", kf + "used_as: [{label: §, at: arg0}]\n", "file.path", "network.address", told, ""},
	{"function.used_as", "at", kf + "used_as: [{label: sql.statement, at: §}]\n", "arg0", "arg1", takes, ""},
	// No rule takes the label, so neither the conditions nor the store are looked at: the warning is of the label, and
	// says that the whole use does nothing.
	{"function.used_as", "only_when", kf + "used_as: [{label: file.path, at: arg0§}]\n", "", ", only_when: [{fact: argument_type_is, of: arg0, types: [string]}]", told, ""},
	{"function.used_as", "only_when", kf + "used_as: [{label: sql.statement, at: arg0§}]\n", "", ", only_when: [{fact: argument_type_is, of: arg0, types: [string]}]", takes, ""},
	{"function.used_as", "not_when", kf + "used_as: [{label: sql.statement, at: arg0§}]\n", "", ", not_when: [{fact: argument_constant_is, of: arg1, values: [x]}]", takes, ""},
	{"function.used_as", "store", kf + "used_as: [{label: store.write, at: arg0, store: {name: §, key: {fixed: k}}}]\n", "n", "o", told, ""},
	{"function.used_as.store", "name", kf + "used_as: [{label: store.write, at: arg0, store: {name: §, key: {fixed: k}}}]\n", "n", "o", told, ""},
	{"function.used_as.store", "key", kf + "used_as: [{label: store.write, at: arg0, store: {name: n, key: {§: k}}}]\n", "fixed", "from_names", told, ""},
	{"function.used_as.store.key", "fixed", kf + "used_as: [{label: store.write, at: arg0, store: {name: n, key: {fixed: §}}}]\n", "k", "l", told, ""},
	{"function.used_as.store.key", "type_of_value", kf + "used_as: [{label: store.write, at: arg0, store: {name: n, key: {type_of_value: §}}}]\n", "k", "l", told, ""},
	{"function.used_as.store.key", "from_names", kf + "used_as: [{label: store.write, at: arg0, store: {name: n, key: {from_names: §}}}]\n", "k", "l", told, ""},
	{"function.used_as.store.key", "constant_argument", kf + "used_as: [{label: store.write, at: arg0, store: {name: n, key: {constant_argument: §}}}]\n", "arg1", "arg2", told, ""},
	{"function.used_as.store.key", "prefix", kf + "used_as: [{label: store.write, at: arg0, store: {name: n, key: {constant_argument: arg1§}}}]\n", "", ", prefix: true", told, ""},
	{"function.used_as.only_when(argument_type_is)", "fact", kf + "used_as: [{label: sql.statement, at: arg0, only_when: [{fact: §, of: arg0, types: [string]}]}]\n", "argument_type_is", "argument_is", refused, CodeUnknownCondition},
	{"function.used_as.only_when(argument_type_is)", "of", kf + "used_as: [{label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: §, types: [string]}]}]\n", "arg0", "arg1", takes, ""},
	{"function.used_as.only_when(argument_type_is)", "types", kf + "used_as: [{label: sql.statement, at: arg0, only_when: [{fact: argument_type_is, of: arg0, types: [§]}]}]\n", "string", "int", takes, ""},
	{"function.used_as.not_when(argument_constant_is)", "of", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_constant_is, of: §, values: [x]}]}]\n", "arg1", "arg2", takes, ""},
	{"function.used_as.not_when(argument_constant_is)", "values", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_constant_is, of: arg1, values: [§]}]}]\n", "x", "y", takes, ""},
	{"function.used_as.not_when(argument_constant_is)", "media_type", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_constant_is, of: arg1, values: [x]§}]}]\n", "", ", media_type: true", takes, ""},
	{"function.used_as.not_when(argument_map_entry_is)", "of", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_map_entry_is, of: §, key: k, values: [x]}]}]\n", "arg1", "arg2", takes, ""},
	{"function.used_as.not_when(argument_map_entry_is)", "key", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_map_entry_is, of: arg1, key: §, values: [x]}]}]\n", "k", "l", takes, ""},
	{"function.used_as.not_when(argument_map_entry_is)", "values", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_map_entry_is, of: arg1, key: k, values: [§]}]}]\n", "x", "y", takes, ""},
	{"function.used_as.not_when(argument_map_entry_is)", "ignore_case", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_map_entry_is, of: arg1, key: k, values: [x]§}]}]\n", "", ", ignore_case: true", takes, ""},
	{"function.used_as.not_when(argument_map_entry_is)", "media_type", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: argument_map_entry_is, of: arg1, key: k, values: [x]§}]}]\n", "", ", media_type: true", takes, ""},
	{"function.used_as.not_when(earlier_header_is)", "on", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: earlier_header_is, \"on\": §, via: a.H, set: a.Set, key: k, values: [x]}]}]\n", "recv", "arg1", takes, ""},
	{"function.used_as.not_when(earlier_header_is)", "via", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: earlier_header_is, \"on\": recv, via: §, set: a.Set, key: k, values: [x]}]}]\n", "a.H", "a.I", takes, ""},
	{"function.used_as.not_when(earlier_header_is)", "set", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: earlier_header_is, \"on\": recv, via: a.H, set: §, key: k, values: [x]}]}]\n", "a.Set", "a.Add", takes, ""},
	{"function.used_as.not_when(earlier_header_is)", "key", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: earlier_header_is, \"on\": recv, via: a.H, set: a.Set, key: §, values: [x]}]}]\n", "k", "l", takes, ""},
	{"function.used_as.not_when(earlier_header_is)", "values", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: earlier_header_is, \"on\": recv, via: a.H, set: a.Set, key: k, values: [§]}]}]\n", "x", "y", takes, ""},
	{"function.used_as.not_when(earlier_header_is)", "seal", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: earlier_header_is, \"on\": recv, via: a.H, set: a.Set, key: k, values: [x]§}]}]\n", "", ", seal: a.W", takes, ""},
	{"function.used_as.not_when(earlier_header_is)", "ignore_case", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: earlier_header_is, \"on\": recv, via: a.H, set: a.Set, key: k, values: [x]§}]}]\n", "", ", ignore_case: true", takes, ""},
	{"function.used_as.not_when(earlier_header_is)", "media_type", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: earlier_header_is, \"on\": recv, via: a.H, set: a.Set, key: k, values: [x]§}]}]\n", "", ", media_type: true", takes, ""},

	{"function.used_as.not_when(argument_constant_is)", "fact", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: §, of: arg1, values: [x]}]}]\n", "argument_constant_is", "none_is", refused, CodeUnknownCondition},
	{"function.used_as.not_when(argument_map_entry_is)", "fact", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: §, of: arg1, key: k, values: [x]}]}]\n", "argument_map_entry_is", "none_is", refused, CodeUnknownCondition},
	{"function.used_as.not_when(earlier_header_is)", "fact", kf + "used_as: [{label: sql.statement, at: arg0, not_when: [{fact: §, \"on\": recv, via: a.H, set: a.Set, key: k, values: [x]}]}]\n", "earlier_header_is", "none_is", refused, CodeUnknownCondition},
	// moves and numeric_moves
	{"function.moves", "from", kf + "moves: [{from: §, to: result}]\n", "arg0", "arg1", takes, ""},
	{"function.moves", "to", kf + "moves: [{from: arg0, to: §}]\n", "result0", "result1", takes, ""},
	{"function.moves", "alias", kf + "moves: [{from: arg0, to: result0§}]\n", "", ", alias: true", takes, ""},
	{"function.moves", "keep_shape", kf + "moves: [{from: arg0, to: result0§}]\n", "", ", keep_shape: true", takes, ""},
	{"function.moves", "through_pointer", kf + "moves: [{from: arg0, to: result0, keep_shape: true§}]\n", "", ", through_pointer: true", takes, ""},
	{"function.moves", "into_held", kf + "moves: [{from: arg0, to: arg1§}]\n", "", ", into_held: true", takes, ""},
	{"function.moves", "same_shape", kf + "moves: [{from: arg0, to: result0§}]\n", "", ", same_shape: true", takes, ""},
	{"function.moves", "same_shape_if_target", kf + "moves: [{from: arg0, to: arg1§}]\n", "", ", same_shape_if_target: true", takes, ""},
	{"function.moves", "bare", kf + "moves: [{from: arg0, to: result0§}]\n", "", ", bare: true", takes, ""},
	{"function.moves", "channel", kf + "moves: [{from: arg0, to: arg1§}]\n", "", ", channel: true", takes, ""},
	{"function.moves", "error_operands", kf + "moves: [{from: args, to: result0§}]\n", "", ", error_operands: bare", takes, ""},
	{"function.moves", "approximate", kf + "moves: [{from: arg0, to: result0§}]\n", "", ", approximate: why", takes, ""},
	{"function.numeric_moves", "from", kmv + "numeric_moves: [{from: §, to: result}]\n", "arg1", "arg2", takes, ""},
	{"function.numeric_moves", "to", kmv + "numeric_moves: [{from: arg1, to: §}]\n", "result", "result1", takes, ""},
	{"function.numeric_moves", "approximate", kmv + "numeric_moves: [{from: arg1, to: result§}]\n", "", ", approximate: why", takes, ""},

	// callbacks and calls
	{"function.callbacks", "function_at", kf + "callbacks: [{function_at: §, value_from: [{label: http.request, at: arg0}]}]\n", "arg0", "arg1", takes, ""},
	{"function.callbacks", "value_from", kf + "callbacks: [{function_at: arg0, value_from: [§]}]\n", "{label: http.request, at: arg0}", "{label: http.request, at: arg1}", takes, ""},
	{"function.callbacks.value_from", "label", kf + "callbacks: [{function_at: arg0, value_from: [{label: §, at: arg0}]}]\n", "http.request", "file.content", takes, ""},
	{"function.callbacks.value_from", "at", kf + "callbacks: [{function_at: arg0, value_from: [{label: http.request, at: §}]}]\n", "arg0", "args", takes, ""},
	{"function.callbacks.value_from", "store", kf + "callbacks: [{function_at: arg0, value_from: [{label: store.read, at: arg0§}]}]\n", "", ", store: {name: n, key: {fixed: k}}", refused, CodeNoCurrentForm},
	{"function.callbacks.value_from.store", "name", kf + "callbacks: [{function_at: arg0, value_from: [{label: store.read, at: arg0, store: {name: §, key: {fixed: k}}}]}]\n", "n", "o", refused, CodeNoCurrentForm},
	{"function.callbacks.value_from.store", "key", kf + "callbacks: [{function_at: arg0, value_from: [{label: store.read, at: arg0, store: {name: n§}}]}]\n", "", ", key: {fixed: k}", refused, CodeNoCurrentForm},
	{"function.callbacks.value_from.store.key", "fixed", kf + "callbacks: [{function_at: arg0, value_from: [{label: store.read, at: arg0, store: {name: n, key: {fixed: §}}}]}]\n", "k", "l", refused, CodeNoCurrentForm},
	{"function.callbacks.value_from.store.key", "type_of_value", kf + "callbacks: [{function_at: arg0, value_from: [{label: store.read, at: arg0, store: {name: n, key: {type_of_value: §}}}]}]\n", "k", "l", refused, CodeNoCurrentForm},
	{"function.callbacks.value_from.store.key", "from_names", kf + "callbacks: [{function_at: arg0, value_from: [{label: store.read, at: arg0, store: {name: n, key: {from_names: §}}}]}]\n", "k", "l", refused, CodeNoCurrentForm},
	{"function.callbacks.value_from.store.key", "constant_argument", kf + "callbacks: [{function_at: arg0, value_from: [{label: store.read, at: arg0, store: {name: n, key: {constant_argument: §}}}]}]\n", "arg0", "arg1", refused, CodeNoCurrentForm},
	{"function.callbacks.value_from.store.key", "prefix", kf + "callbacks: [{function_at: arg0, value_from: [{label: store.read, at: arg0, store: {name: n, key: {constant_argument: arg0§}}}]}]\n", "", ", prefix: true", refused, CodeNoCurrentForm},
	{"function.calls", "function_at", kf + "calls: [{function_at: §}]\n", "arg0", "arg1", takes, ""},
	{"function.calls", "method", kf + "calls: [{method: §, with: [recv]}]\n", "a", "b", takes, ""},
	{"function.calls", "with", kf + "calls: [{function_at: arg0§}]\n", "", ", with: [arg1]", takes, ""},
	{"function.calls", "params", kf + "calls: [{function_at: arg0§}]\n", "", ", params: 2", takes, ""},
	{"function.calls", "return_to", kf + "calls: [{function_at: arg0, with: [arg1]§}]\n", "", ", return_to: result", takes, ""},
	{"function.calls", "mode", kf + "calls: [{function_at: arg0§}]\n", "", ", mode: go", takes, ""},
	{"function.calls", "checked_by", kf + "calls: [{method: a, with: [recv]§}]\n", "", ", checked_by: cell", takes, ""},
	{"function.calls.with", "param", kf + "calls: [{function_at: arg0, with: [{param: §, from: arg1}, {param: 2, from: arg2}]}]\n", "0", "1", takes, ""},
	{"function.calls.with", "from", kf + "calls: [{function_at: arg0, with: [{param: 0, from: §}]}]\n", "arg1", "arg2", takes, ""},

	// A rule file.
	{"", "rules", kr + "§", kpair, strings.Replace(kpair, "mine", "other", 1), takes, ""},
	{"", "rule_set", "§rules:\n" + kpair, "", "rule_set: x\n", refused, CodeBundledOnly},
	{"rule", "rule", kr + "- rule: §\n  pairs:\n  - {pair: p, " + kfrom + ", " + kuse + "}\n", "mine", "other", takes, ""},
	{"rule", "pairs", kr + "- rule: mine\n  pairs:\n  - {pair: p, " + kfrom + ", " + kuse + "}\n  §", "", "- {pair: q, " + kfrom + ", used_as: [{function: a.G, at: arg0}]}\n", takes, ""},
	{"rule", "not_reported_when_checked", kr + kpair + "  §", "", "not_reported_when_checked: [html.escaped]", takes, ""},
	{"rule", "also_report_when_checked", kr + kpair + "  §", "", "also_report_when_checked: [url.host_fixed]", refused, CodeNoCurrentForm},
	{"rule", "rationale", kr + kpair + "  §", "", "rationale: why", takes, ""},
	// Of a use that a rule names by the function, the provenance of the rule is read; of one by a label, it is not.
	{"rule", "rationale", kr + "- rule: mine\n  pairs:\n  - {pair: p, " + kfrom + ", used_as: [{label: file.path}]}\n  §", "", "rationale: why", note, ""},
	{"rule", "decision", kr + kpair + "  §", "", "decision: d1", refused, CodeBundledOnly},
	{"rule", "decision", kr + "- rule: mine\n  pairs:\n  - {pair: p, " + kfrom + ", used_as: [{label: file.path}]}\n  §", "", "decision: d1", refused, CodeBundledOnly},
	{"rule.pairs", "pair", kr + "- rule: mine\n  pairs:\n  - {pair: §, " + kfrom + ", " + kuse + "}\n- extend: mine\n  add: {to_pair: {p: {used_as: [{function: a.G, at: arg0}]}}}\n", "p", "q", refused, CodeUnknownPair},
	{"rule.pairs", "value_from", kr + "- rule: mine\n  pairs:\n  - {pair: p, value_from: §, " + kuse + "}\n", "[{label: \"*\"}]", "[{label: file.content}]", takes, ""},
	{"rule.pairs", "used_as", kr + "- rule: mine\n  pairs:\n  - {pair: p, " + kfrom + ", used_as: [§]}\n", "{function: a.F, at: arg0}", "{function: a.G, at: arg0}", takes, ""},
	{"rule.pairs.value_from", "label", kr + "- rule: mine\n  pairs:\n  - {pair: p, value_from: [{label: §}], " + kuse + "}\n", "\"*\"", "file.content", takes, ""},
	{"rule.pairs.value_from", "any_except", kr + "- rule: mine\n  pairs:\n  - {pair: p, value_from: {any_except: [§]}, " + kuse + "}\n", "file.content", "http.*, rpc.*, cli.*, vcs.*, archive.entry_name, validation.target", takes, ""},
	{"rule.pairs.used_as", "label", kr + "- rule: mine\n  pairs:\n  - {pair: p, " + kfrom + ", used_as: [{label: §}]}\n", "sql.statement", "file.path", takes, ""},
	{"rule.pairs.used_as", "function", kr + "- rule: mine\n  pairs:\n  - {pair: p, " + kfrom + ", used_as: [{function: §, at: arg0}]}\n", "a.F", "a.G", takes, ""},
	{"rule.pairs.used_as", "at", kr + "- rule: mine\n  pairs:\n  - {pair: p, " + kfrom + ", used_as: [{function: a.F, at: §}]}\n", "arg0", "arg1", takes, ""},
	{"extend", "extend", kr + "- extend: §\n  add: {to_pair: {input: {used_as: [{function: a.F, at: arg0}]}}}\n", "sql", "nosuch", refused, CodeNoExtendTarget},
	{"extend", "add", kr + "- extend: sql\n  add: {§}\n", "to_pair: {input: {used_as: [{function: a.F, at: arg0}]}}", "to_pair: {input: {used_as: [{function: a.G, at: arg0}]}}", takes, ""},
	// an extend that repeats a part of what it adds
	{"extend", "add", kr + "- extend: sql\n  add: {to_pair: {input: {used_as: [{function: a.F, at: arg0}§]}}}\n", "", ", {label: sql.statement}", told, ""},
	{"extend", "rationale", kr + "- extend: sql\n  add: {to_pair: {input: {used_as: [{function: a.F, at: arg0}]}}}\n  §", "", "rationale: why", takes, ""},
	{"extend", "decision", kr + "- extend: sql\n  add: {to_pair: {input: {used_as: [{function: a.F, at: arg0}]}}}\n  §", "", "decision: d1", refused, CodeBundledOnly},
	{"extend.add", "pairs", kr + "- extend: sql\n  add: {§}\n", "not_reported_when_checked: [html.escaped]", "pairs: [{pair: q, " + kfrom + ", " + kuse + "}]", takes, ""},
	{"extend.add", "to_pair", kr + "- extend: sql\n  add: {§}\n", "not_reported_when_checked: [html.escaped]", "to_pair: {input: {" + kuse + "}}", takes, ""},
	{"extend.add", "not_reported_when_checked", kr + "- extend: sql\n  add: {§}\n", "not_reported_when_checked: [html.escaped]", "not_reported_when_checked: [url.percent_encoded]", takes, ""},
	{"extend.add", "also_report_when_checked", kr + "- extend: sql\n  add: {§}\n", "not_reported_when_checked: [html.escaped]", "also_report_when_checked: [url.host_fixed]", refused, CodeNoCurrentForm},
	{"extend.add.pairs", "pair", kr + "- extend: sql\n  add: {pairs: [{pair: §, " + kfrom + ", " + kuse + "}]}\n", "q", "input", refused, CodeDuplicatePair},
	{"extend.add.pairs", "value_from", kr + "- extend: sql\n  add: {pairs: [{pair: q, value_from: §, " + kuse + "}]}\n", "[{label: \"*\"}]", "[{label: file.content}]", takes, ""},
	{"extend.add.pairs", "used_as", kr + "- extend: sql\n  add: {pairs: [{pair: q, " + kfrom + ", used_as: [§]}]}\n", "{function: a.F, at: arg0}", "{function: a.G, at: arg0}", takes, ""},
	{"extend.add.pairs.value_from", "label", kr + "- extend: sql\n  add: {pairs: [{pair: q, value_from: [{label: §}], " + kuse + "}]}\n", "\"*\"", "file.content", takes, ""},
	{"extend.add.pairs.value_from", "any_except", kr + "- extend: sql\n  add: {pairs: [{pair: q, value_from: {any_except: [§]}, " + kuse + "}]}\n", "file.content", "http.*, rpc.*, cli.*, vcs.*, archive.entry_name, validation.target", takes, ""},
	{"extend.add.pairs.used_as", "function", kr + "- extend: sql\n  add: {pairs: [{pair: q, " + kfrom + ", used_as: [{function: §, at: arg0}]}]}\n", "a.F", "a.G", takes, ""},
	{"extend.add.pairs.used_as", "at", kr + "- extend: sql\n  add: {pairs: [{pair: q, " + kfrom + ", used_as: [{function: a.F, at: §}]}]}\n", "arg0", "arg1", takes, ""},
	{"extend.add.to_pair.*.value_from", "label", kr + "- extend: sql\n  add: {to_pair: {input: {value_from: [{label: §}]}}}\n- rule: mine\n  pairs:\n  - {pair: p, " + kfrom + ", " + kuse + "}\n", "file.content", "cli.stdin", takes, ""},
	{"extend.add.to_pair.*.used_as", "function", kr + "- extend: sql\n  add: {to_pair: {input: {used_as: [{function: §, at: arg0}]}}}\n", "a.F", "a.G", takes, ""},
	{"extend.add.to_pair.*.used_as", "at", kr + "- extend: sql\n  add: {to_pair: {input: {used_as: [{function: a.F, at: §}]}}}\n", "arg0", "arg1", takes, ""},
	{"extend.add.to_pair.*.used_as", "label", kr + kpair + "- extend: mine\n  add: {to_pair: {p: {used_as: [{label: §}]}}}\n", "file.path", "sql.statement", takes, ""},
	{"extend.add.to_pair.*", "value_from", kr + "- extend: sql\n  add: {to_pair: {input: {" + kuse + "§}}}\n", "", ", value_from: [{label: file.content}]", takes, ""},
	{"extend.add.to_pair.*", "used_as", kr + "- extend: sql\n  add: {to_pair: {input: {value_from: [{label: file.content}]§}}}\n", "", ", " + kuse, takes, ""},
	{"cancel", "cancel", kr + kpair + "§", "", "- cancel: sql\n", takes, ""},
	{"cancel", "rationale", kr + "- cancel: sql\n  §", "", "rationale: why", note, ""},
	{"cancel", "decision", kr + "- cancel: sql\n  §", "", "decision: d1", refused, CodeBundledOnly},
}

// keyRun is what a run makes of a user's file.
type keyRun struct {
	sets     []model.RuleSet
	warnings []model.UnreceivedLabel
	idle     []model.IdleLine
	errs     string
}

// run layers the user's file on the bundled ones and makes what the CLI makes of them: the rule sets, and the warning of
// a line that does nothing (noteUnreceivedLabels, noteIdleLines). What a file takes out of the bundled ones (Removals)
// is not such a warning.
func run(t *testing.T, user string) keyRun {
	t.Helper()
	var out keyRun
	fail := func(err error) keyRun {
		var errs Errors
		if !errors.As(err, &errs) {
			t.Fatalf("%s: %v", user, err)
		}
		return keyRun{errs: errs.Error()}
	}
	set, err := Load([]File{
		{Name: "bundled.yaml", Data: []byte(keyBaseModel), Bundled: true},
		{Name: "bundled-rules.yaml", Data: []byte(keyBaseRules), Bundled: true},
		{Name: "u.yaml", Data: []byte(user)},
	})
	if err != nil {
		return fail(err)
	}
	l, err := set.Layer(Options{Mismatched: map[Signed]bool{{"go", "a.F", "func(bool)"}: true}})
	if err != nil {
		return fail(err)
	}
	for _, f := range l.Files {
		rs, err := l.RuleSet(f.FileID)
		if err != nil {
			return fail(err)
		}
		if !f.Bundled {
			out.warnings = append(out.warnings, l.Unreceived(f.FileID)...)
			out.idle = append(out.idle, l.Idle(f.FileID)...)
		}
		out.sets = append(out.sets, *rs)
	}
	return out
}

func (row keyRow) String() string {
	return fmt.Sprintf("%s/%s %q→%q", row.place, row.key, row.off, row.on)
}

func (row keyRow) texts() (off, on string) {
	return strings.Replace(row.file, "§", row.off, 1), strings.Replace(row.file, "§", row.on, 1)
}

// itemLine is the line, in the file written as on, of the item that has the key: an item of entries or of rules, or
// else a key of the file. Every row writes those unindented and what is in them indented or on the same line.
func (row keyRow) itemLine() int {
	before, _, _ := strings.Cut(row.file, "§")
	_, on := row.texts()
	lines := strings.Split(on, "\n")
	i := strings.Count(before, "\n")
	for strings.HasPrefix(lines[i], " ") {
		i--
	}
	return i + 1
}

// warnsOf says whether the run warns of that line.
func (r keyRun) warnsOf(line int) bool {
	return slices.ContainsFunc(r.warnings, func(w model.UnreceivedLabel) bool { return w.Line == line }) ||
		slices.ContainsFunc(r.idle, func(w model.IdleLine) bool { return w.Line == line })
}

func TestKeyTable(t *testing.T) {
	for _, row := range keyTable {
		t.Run(row.String(), func(t *testing.T) {
			off, on := row.texts()
			// a row whose two texts are one text compares nothing, but for a key that is the file itself
			if off == on && row.key != "model" {
				t.Fatalf("off and on are the same file")
			}
			a, b := run(t, off), run(t, on)
			if row.key == "model" {
				b = run(t, strings.Replace(on, "c/d", "c/e", 1))
			}
			var got effect
			switch {
			case b.errs != "":
				got = refused
				if !strings.Contains(b.errs, string(row.code)) {
					t.Errorf("error %q; want %s", b.errs, row.code)
				}
			case a.errs != "":
				got = takes // the key is what makes the file one that can be taken
			case !reflect.DeepEqual(a.sets, b.sets):
				got = takes
			case b.warnsOf(row.itemLine()):
				got = told
			default:
				got = note // nothing differs, and the line of the item is not warned of
			}
			if got != row.want {
				t.Errorf("%s; want %s (warnings %v, idle %v)\n%s", got, row.want, b.warnings, b.idle, on)
			}
		})
	}
}
