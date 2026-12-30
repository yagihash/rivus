package graphdb

import "slices"

// The neighbours of several functions are read at once, so that a search that expands a level of functions asks a few statements
// and not one for each. What a function gets does not depend on which others were asked with it: the edges are in one total order
// (their position, then their rows), and each function gets its own of them in that order.

// ReadAhead is the most functions that one statement reads the neighbours of. A search that reads ahead takes a level in slices
// of this, so that one that stops early has read little of what it does not use.
const ReadAhead = inChunk

// OutEdges are the calls each of the functions makes (forward), by function; with f.Refs the references follow the calls.
func (d *DB) OutEdges(from []int64, f EdgeFilter) (map[int64][]Edge, error) {
	return d.neighbours(from, f, "e.from_func", "r.owner_func", func(e *Edge) int64 { return e.From })
}

// InEdges are the calls that reach each of the functions (backward), by function.
func (d *DB) InEdges(to []int64, f EdgeFilter) (map[int64][]Edge, error) {
	return d.neighbours(to, f, "e.to_func", "r.target_func", func(e *Edge) int64 { return e.To })
}

func (d *DB) neighbours(ids []int64, f EdgeFilter, col, refCol string, key func(*Edge) int64) (map[int64][]Edge, error) {
	out := map[int64][]Edge{}
	add := func(edges []Edge) {
		for i := range edges {
			k := key(&edges[i])
			out[k] = append(out[k], edges[i])
		}
	}
	s, m := f.args()
	for chunk := range slices.Chunk(distinct(ids), ReadAhead) {
		in, args := inArgs(chunk)
		edges, err := d.edges(`SELECT `+edgeCols+` `+edgeJoin+` WHERE `+col+` IN (`+in+`) `+edgeFilterSQL, append(slices.Clone(args), s, m)...)
		if err != nil {
			return nil, err
		}
		add(edges)
		if !f.Refs {
			continue
		}
		refs, err := d.refEdges(refCol+` IN (`+in+`)`, args...)
		if err != nil {
			return nil, err
		}
		add(refs)
	}
	return out, nil
}

// distinct is the ids without one twice, in the order given (one that is in two slices would get its edges twice).
func distinct(ids []int64) []int64 {
	seen := make(map[int64]bool, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// HubRef is a dynamic call site with many candidates.
type HubRef struct {
	ID    int64
	NCand int
}

// HubOut are the dynamic calls of each of the functions with more than max candidates (all
// of them: the callers count them without a limit, and name the largest).
func (d *DB) HubOut(fns []int64, max int) (map[int64][]HubRef, error) {
	return d.hubRefs(fns, max, func(in string) string {
		return `SELECT func_id, id, ncand FROM callsites WHERE func_id IN (` + in + `) AND kind IN ('interface','value') AND ncand > ?`
	})
}

// HubIn are the dynamic calls with more than max candidates that may reach each of the
// functions (a call site once, however many of its candidates are the function).
func (d *DB) HubIn(fns []int64, max int) (map[int64][]HubRef, error) {
	return d.hubRefs(fns, max, func(in string) string {
		return `SELECT DISTINCT to_func, callsite_id, ncand FROM edges WHERE to_func IN (` + in + `) AND kind != 'static' AND ncand > ?`
	})
}

func (d *DB) hubRefs(ids []int64, max int, query func(in string) string) (map[int64][]HubRef, error) {
	out := map[int64][]HubRef{}
	for chunk := range slices.Chunk(distinct(ids), ReadAhead) {
		in, args := inArgs(chunk)
		if err := d.scanHubs(out, query(in), append(args, max)...); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (d *DB) scanHubs(out map[int64][]HubRef, q string, args ...any) error {
	rows, err := d.db.Query(q, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var fn int64
		var h HubRef
		if err := rows.Scan(&fn, &h.ID, &h.NCand); err != nil {
			return err
		}
		out[fn] = append(out[fn], h)
	}
	return rows.Err()
}
