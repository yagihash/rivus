package model

import "slices"

// PathCanonicalizer gives the name that a program uses for a name that a rule writes. The rules of a Rust crate name an item by the
// path that the crate shows (`axum::extract::Query`), and the extractor names it by where it is defined (`axum::extract::query::Query`),
// and says so in its aliases (ir.TypeCanon). The same holds for a Dart library that shows a name by `export`
// (`package:lib/lib.dart#Req` for `package:lib/src/req.dart#Req`). CanonPath resolves the longest prefix of a `::` path (in a Dart name
// with a `#`, also of the `.` after it) that is an alias, so the method of a type (`axum::extract::Query::m`,
// `package:lib/lib.dart#Req.m`) follows the type; Canon resolves the names inside a type (`&axum::extract::Query<T>`).
type PathCanonicalizer interface {
	Canon(string) string
	CanonPath(string) string
}

// Canonicalize renames what the rules name to the names of the program, through its aliases: the symbols that key the rules, the
// symbols they hold, the package variables that hold nothing, and the types of the param_type sources. A rule that names the public path and one that names the definition then
// meet the same name. A name with no alias stays as it is, so a program without aliases is not changed.
func (r *Rules) Canonicalize(c PathCanonicalizer) {
	sym := c.CanonPath
	r.CallSources = canonKeys(r.CallSources, sym, func(s Source, to string) Source { s.Symbol = to; return s })
	r.ParamFuncs = canonKeys(r.ParamFuncs, sym, func(s Source, to string) Source { s.Symbol = to; return s })
	r.OwnResults = canonKeys(r.OwnResults, sym, func(o OwnResult, to string) OwnResult { o.Symbol = to; return o })
	r.CallbackParams = canonKeys(r.CallbackParams, sym, func(s CallbackParam, to string) CallbackParam { s.Symbol = to; return s })
	r.Sinks = canonKeys(r.Sinks, sym, func(s Sink, to string) Sink { s.Symbol = to; return s })
	r.Sanitizers = canonKeys(r.Sanitizers, sym, func(s Sanitizer, to string) Sanitizer { s.Symbol = to; return s })
	r.Propagators = canonKeys(r.Propagators, sym, func(s Propagator, to string) Propagator { s.Symbol = to; return s })
	r.Calls = canonSet(r.Calls, sym)
	r.ReadImpls = canonSet(r.ReadImpls, sym)
	r.SelfFirst = canonSet(r.SelfFirst, sym)
	r.ConfigReads = canonSet(r.ConfigReads, sym)
	r.RunsRecv = canonSet(r.RunsRecv, sym)
	r.Roles = canonRoles(r.Roles, sym)
	r.GlobalsHoldNothing = canonSet(r.GlobalsHoldNothing, sym)
	r.DeclaredTypes = slices.Clone(r.DeclaredTypes)
	for i := range r.DeclaredTypes {
		r.DeclaredTypes[i].name = sym(r.DeclaredTypes[i].name)
	}
	r.keptUnits = keptUnits(r.Propagators)
	for i := range r.ParamTypes {
		r.ParamTypes[i].Type = c.Canon(r.ParamTypes[i].Type)
	}
}

func canonKeys[V any](m map[string][]V, canon func(string) string, set func(V, string) V) map[string][]V {
	out := make(map[string][]V, len(m))
	for k, vs := range m {
		to := canon(k)
		for _, v := range vs {
			if to != k {
				v = set(v, to)
			}
			out[to] = append(out[to], v)
		}
	}
	return out
}

func canonSet(m map[string]bool, canon func(string) string) map[string]bool {
	out := make(map[string]bool, len(m))
	for k, v := range m {
		out[canon(k)] = v
	}
	return out
}
