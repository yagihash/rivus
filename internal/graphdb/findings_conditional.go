package graphdb

import (
	"fmt"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/taint"
)

func (w *findingWriter) conditionals(fd *taint.Finding) error {
	for i := range fd.ConditionalNodes {
		if err := w.conditional(fd.ID, i, &fd.ConditionalNodes[i]); err != nil {
			return err
		}
	}
	return nil
}

func (w *findingWriter) conditional(id string, seq int, c *taint.ConditionalNode) error {
	loc, err := w.place(c.Location)
	if err != nil {
		return err
	}
	var cs ir.Position
	if c.CallSite != nil {
		cs = *c.CallSite
	}
	csFile, err := w.place(cs)
	if err != nil {
		return err
	}
	prov := c.Provenance
	var provArg string
	if prov != nil {
		provArg = prov.Argument
	}
	if _, err := w.tx.Exec(`INSERT INTO finding_conditionals(finding_id,seq,function,file_id,line,col,offset,kind,branch_condition,derived_from,has_call_site,
		call_site_file_id,call_site_line,call_site_col,call_site_offset,call_site_argument,argument,resolved,function_source,has_provenance,provenance_argument)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		id, seq, c.Function, loc, c.Location.Line, c.Location.Column, c.Location.Offset, c.Kind, c.BranchCondition, c.DerivedFrom, c.CallSite != nil,
		csFile, cs.Line, cs.Column, cs.Offset, c.CallSiteArgument, c.Argument, c.Resolved, c.FunctionSource, prov != nil, provArg); err != nil {
		return err
	}
	for k, v := range c.Outcomes {
		if _, err := w.tx.Exec(`INSERT INTO finding_conditional_outcomes(finding_id,seq,key,value) VALUES(?,?,?,?)`, id, seq, k, v); err != nil {
			return err
		}
	}
	if prov == nil {
		return nil
	}
	for n, r := range prov.Resolved {
		file, err := w.place(r.CallSite)
		if err != nil {
			return err
		}
		if _, err := w.tx.Exec(`INSERT INTO finding_conditional_resolved(finding_id,seq,n,value,file_id,line,col,offset,certainty) VALUES(?,?,?,?,?,?,?,?,?)`,
			id, seq, n, r.Value, file, r.CallSite.Line, r.CallSite.Column, r.CallSite.Offset, r.Certainty); err != nil {
			return err
		}
	}
	for n, u := range prov.Unresolved {
		file, err := w.place(u.Position)
		if err != nil {
			return err
		}
		if _, err := w.tx.Exec(`INSERT INTO finding_conditional_unresolved(finding_id,seq,n,terminal_kind,attributable_to,detail,file_id,line,col,offset,snippet) VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
			id, seq, n, u.TerminalKind, u.AttributableTo, u.Detail, file, u.Position.Line, u.Position.Column, u.Position.Offset, u.Snippet); err != nil {
			return err
		}
		for list, vs := range map[string][]string{"chain": u.Chain, "candidates": u.Candidates} {
			for i, v := range vs {
				if _, err := w.tx.Exec(`INSERT INTO finding_conditional_unresolved_lists(finding_id,seq,n,list,i,value) VALUES(?,?,?,?,?,?)`, id, seq, n, list, i, v); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// readConditionals puts the conditional nodes, with the tracing of their values, on the findings.
func (d *DB) readConditionals(byID map[string]*taint.Finding) error {
	given, err := d.directives()
	if err != nil {
		return err
	}
	rows, err := d.db.Query(`SELECT c.finding_id, c.seq, c.function, coalesce(f.path,''), c.line, c.col, c.offset, c.kind, c.branch_condition, c.derived_from,
		c.has_call_site, coalesce(g.path,''), c.call_site_line, c.call_site_col, c.call_site_offset, c.call_site_argument, c.argument, c.resolved,
		c.function_source, c.has_provenance, c.provenance_argument
		FROM finding_conditionals c LEFT JOIN files f ON f.id = c.file_id LEFT JOIN files g ON g.id = c.call_site_file_id ORDER BY c.finding_id, c.seq`)
	if err != nil {
		return err
	}
	type key struct {
		id  string
		seq int
	}
	nodes := map[key]*taint.ConditionalNode{}
	var order []key
	for rows.Next() {
		var k key
		var c taint.ConditionalNode
		var hasCS, hasProv bool
		var cs ir.Position
		var provArg string
		if err := rows.Scan(&k.id, &k.seq, &c.Function, &c.Location.File, &c.Location.Line, &c.Location.Column, &c.Location.Offset, &c.Kind, &c.BranchCondition,
			&c.DerivedFrom, &hasCS, &cs.File, &cs.Line, &cs.Column, &cs.Offset, &c.CallSiteArgument, &c.Argument, &c.Resolved, &c.FunctionSource, &hasProv, &provArg); err != nil {
			rows.Close()
			return err
		}
		given.apply(&c.Location)
		given.apply(&cs)
		c.Outcomes = map[string]string{}
		if hasCS {
			c.CallSite = &cs
		}
		if hasProv {
			c.Provenance = &taint.Provenance{Argument: provArg, Resolved: []taint.ResolvedValue{}, Unresolved: []taint.UnresolvedValue{}}
		}
		nodes[k] = &c
		order = append(order, k)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if err := d.readConditionalParts(func(id string, seq int) *taint.ConditionalNode { return nodes[key{id, seq}] }); err != nil {
		return err
	}
	for _, k := range order {
		if byID[k.id] == nil {
			return fmt.Errorf("%s: a conditional node is kept for the finding %s, which the file does not hold", d.Path, k.id)
		}
		byID[k.id].ConditionalNodes = append(byID[k.id].ConditionalNodes, *nodes[k])
	}
	return nil
}

// readConditionalParts fills the outcomes and the provenance of the nodes that at finds.
func (d *DB) readConditionalParts(at func(id string, seq int) *taint.ConditionalNode) error {
	given, err := d.directives()
	if err != nil {
		return err
	}
	out, err := d.db.Query(`SELECT finding_id, seq, key, value FROM finding_conditional_outcomes`)
	if err != nil {
		return err
	}
	for out.Next() {
		var id, k, v string
		var seq int
		if err := out.Scan(&id, &seq, &k, &v); err != nil {
			out.Close()
			return err
		}
		n := at(id, seq)
		if n == nil {
			out.Close()
			return orphan(d.Path, id, seq)
		}
		n.Outcomes[k] = v
	}
	out.Close()
	if err := out.Err(); err != nil {
		return err
	}
	res, err := d.db.Query(`SELECT r.finding_id, r.seq, r.value, coalesce(f.path,''), r.line, r.col, r.offset, r.certainty
		FROM finding_conditional_resolved r LEFT JOIN files f ON f.id = r.file_id ORDER BY r.finding_id, r.seq, r.n`)
	if err != nil {
		return err
	}
	for res.Next() {
		var id string
		var seq int
		var r taint.ResolvedValue
		if err := res.Scan(&id, &seq, &r.Value, &r.CallSite.File, &r.CallSite.Line, &r.CallSite.Column, &r.CallSite.Offset, &r.Certainty); err != nil {
			res.Close()
			return err
		}
		given.apply(&r.CallSite)
		n := at(id, seq)
		if n == nil || n.Provenance == nil {
			res.Close()
			return orphan(d.Path, id, seq)
		}
		n.Provenance.Resolved = append(n.Provenance.Resolved, r)
	}
	res.Close()
	if err := res.Err(); err != nil {
		return err
	}
	un, err := d.db.Query(`SELECT u.finding_id, u.seq, u.n, u.terminal_kind, u.attributable_to, u.detail, coalesce(f.path,''), u.line, u.col, u.offset, u.snippet
		FROM finding_conditional_unresolved u LEFT JOIN files f ON f.id = u.file_id ORDER BY u.finding_id, u.seq, u.n`)
	if err != nil {
		return err
	}
	for un.Next() {
		var id string
		var seq, n int
		var u taint.UnresolvedValue
		if err := un.Scan(&id, &seq, &n, &u.TerminalKind, &u.AttributableTo, &u.Detail, &u.Position.File, &u.Position.Line, &u.Position.Column, &u.Position.Offset, &u.Snippet); err != nil {
			un.Close()
			return err
		}
		given.apply(&u.Position)
		node := at(id, seq)
		if node == nil || node.Provenance == nil {
			un.Close()
			return orphan(d.Path, id, seq)
		}
		node.Provenance.Unresolved = append(node.Provenance.Unresolved, u)
	}
	un.Close()
	if err := un.Err(); err != nil {
		return err
	}
	ls, err := d.db.Query(`SELECT finding_id, seq, n, list, value FROM finding_conditional_unresolved_lists ORDER BY finding_id, seq, n, list, i`)
	if err != nil {
		return err
	}
	defer ls.Close()
	for ls.Next() {
		var id, list, v string
		var seq, n int
		if err := ls.Scan(&id, &seq, &n, &list, &v); err != nil {
			return err
		}
		node := at(id, seq)
		if node == nil || node.Provenance == nil || n < 0 || n >= len(node.Provenance.Unresolved) {
			ls.Close()
			return orphan(d.Path, id, seq)
		}
		u := &node.Provenance.Unresolved[n]
		switch list {
		case "chain":
			u.Chain = append(u.Chain, v)
		case "candidates":
			u.Candidates = append(u.Candidates, v)
		default:
			return fmt.Errorf("%s: a list %q of an unresolved value, which this rivus does not know", d.Path, list)
		}
	}
	return ls.Err()
}

// orphan is the error of a row of a conditional node whose parent row is not in the file.
func orphan(path, id string, seq int) error {
	return fmt.Errorf("%s: a row is kept for the conditional node %d of the finding %s, which the file does not hold", path, seq, id)
}
