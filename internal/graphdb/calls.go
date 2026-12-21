package graphdb

import (
	"database/sql"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// CallEdge is one row of the listing of every call: a call site and one function it may reach. A call site that
// reaches no function (a builtin, or a call whose callee is not known) has one row with no target (ToFID is "").
// It is the same call graph that the taint analysis walks: the file is written from the sg.Program that the analysis
// uses, so nothing here is derived again.
type CallEdge struct {
	CallSite int64
	// Caller is the ID of the function that holds the call.
	Caller string
	// File, Line and Col are the position of the call (Line 0: the call has no position in the source, as the calls
	// that the SSA builder adds for a defer).
	File      string
	Line, Col int
	Kind      string
	// Callee is the name the call gives (set when no function says it, as for a call through an interface).
	Callee string
	NCand  int
	// The target: ID, symbol, and the position of the declaration (File "" for a function without a body or a position).
	ToFID, ToSymbol string
	ToFile          string
	ToLine, ToCol   int
	ToHasBody       bool
	// Implicit is set on an edge that the call does not write (KindImplicit): the function the call names calls the target in its
	// own code.
	Implicit bool
	// ImplicitUnknown is set on the row that follows the rows of a call site that may call functions that its edges do not name (the
	// row has no target): the function without a body that the call names calls something on what it is given, and which
	// function it is, is not known.
	ImplicitUnknown bool
	// Context is set on an edge that only some callers' arguments give (KindContext): the taint analysis followed the call to the target
	// when a caller passed it.
	Context bool
	// MadeAt are the places ("file:line:col") of the closures that the taint analysis followed this call to the target with (edge_contexts),
	// when it applied the closure at this call; none for the graph that was not written after the analysis.
	MadeAt []string
}

// WalkCalls calls fn for every call site of the functions of the code (of the dependencies too, with deps), one row for
// each function that the call may reach, in an order that does not depend on how the file was written: by the file,
// line and column of the call, then the caller, then the callee. It stops at the first error of fn.
func (d *DB) WalkCalls(deps bool, fn func(CallEdge) error) error {
	q := `SELECT c.id, cf.fid, coalesce(fl.path,''), c.line, c.col, c.kind, coalesce(c.callee,''), c.ncand, c.implicit_unknown, coalesce(e.layer,''), coalesce(e.basis,''),
		coalesce(tf.fid,''), coalesce(tf.symbol,''), coalesce(tfl.path,''), coalesce(tf.line,0), coalesce(tf.col,0), coalesce(tf.has_body,0),
		coalesce((SELECT group_concat(coalesce(rf.path,'') || char(31) || r.line || char(31) || r.col, char(30))
			FROM edge_contexts x JOIN refs r ON r.id = x.ref_id LEFT JOIN files rf ON rf.id = r.file_id
			WHERE x.edge_id = e.rowid), '')
	FROM callsites c
	JOIN funcs cf ON cf.id = c.func_id
	LEFT JOIN files fl ON fl.id = c.file_id
	LEFT JOIN edges e ON e.callsite_id = c.id
	LEFT JOIN funcs tf ON tf.id = e.to_func
	LEFT JOIN files tfl ON tfl.id = tf.file_id`
	if !deps {
		q += ` WHERE cf.dep = 0`
	}
	q += ` ORDER BY coalesce(fl.path,''), c.line, c.col, cf.fid, c.kind, coalesce(c.callee,''), c.id, coalesce(tf.fid,'')`
	rows, err := d.db.Query(q)
	if err != nil {
		return err
	}
	defer rows.Close()
	var pending *CallEdge // the row of the unknown calls of the last call site, given when the next call site starts
	flush := func() error {
		if pending == nil {
			return nil
		}
		u := *pending
		pending = nil
		return fn(u)
	}
	for rows.Next() {
		var e CallEdge
		var body sql.NullInt64
		var unknown int
		var edgeLayer, edgeBasis, madeAt string
		if err := rows.Scan(&e.CallSite, &e.Caller, &e.File, &e.Line, &e.Col, &e.Kind, &e.Callee, &e.NCand, &unknown, &edgeLayer, &edgeBasis,
			&e.ToFID, &e.ToSymbol, &e.ToFile, &e.ToLine, &e.ToCol, &body, &madeAt); err != nil {
			return fmt.Errorf("read calls: %w", err)
		}
		e.ToHasBody = body.Int64 != 0
		e.MadeAt = sortedMadeAt(madeAt)
		e.Implicit = edgeBasis == BasisModel
		e.Context = edgeLayer == LayerFlow
		if pending != nil && pending.CallSite != e.CallSite {
			if err := flush(); err != nil {
				return err
			}
		}
		if unknown != 0 && (pending == nil || pending.CallSite != e.CallSite) {
			u := e
			u.ToFID, u.ToSymbol, u.ToFile, u.ToLine, u.ToCol, u.ToHasBody, u.Implicit, u.Context, u.ImplicitUnknown = "", "", "", 0, 0, false, false, false, true
			pending = &u
		}
		if unknown != 0 && e.ToFID == "" {
			continue // a call with no edge that is not followed says so in the one row of its unknown callees (pending), not twice
		}
		if err := fn(e); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return flush()
}

// sortedMadeAt turns the places of the query (path, line and column joined by char(31), the places by char(30): group_concat does
// not promise the order of its input, so the order is made here) into "file:line:col" in the order of file, line and column.
func sortedMadeAt(raw string) []string {
	if raw == "" {
		return nil
	}
	type place struct {
		path      string
		line, col int
	}
	var ps []place
	for _, rec := range strings.Split(raw, "\x1e") {
		f := strings.Split(rec, "\x1f")
		if len(f) != 3 {
			continue
		}
		line, _ := strconv.Atoi(f[1])
		col, _ := strconv.Atoi(f[2])
		ps = append(ps, place{f[0], line, col})
	}
	sort.Slice(ps, func(i, j int) bool {
		a, b := ps[i], ps[j]
		if a.path != b.path {
			return a.path < b.path
		}
		if a.line != b.line {
			return a.line < b.line
		}
		return a.col < b.col
	})
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.path + ":" + strconv.Itoa(p.line) + ":" + strconv.Itoa(p.col)
	}
	return out
}
