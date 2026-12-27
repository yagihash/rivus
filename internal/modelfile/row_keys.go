package modelfile

import (
	"slices"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
)

// sharedFields reads `shared_fields`: the positions of the results that are one memory.
func (r *reader) sharedFields(v *yaml.Node) []int {
	before := len(r.errs)
	var out []int
	for _, n := range r.list(v, "shared_fields", true) {
		var f int
		if n.Kind != yaml.ScalarNode || n.Tag != "!!int" || n.Decode(&f) != nil {
			r.errorf(CodeValue, n, "write the number of a result, from 0", "%q of shared_fields is not a whole number", n.Value)
			continue
		}
		out = append(out, f)
	}
	if len(r.errs) == before {
		if err := model.ValidateSharedFields(out, "row"); err != nil {
			r.errorf(CodeValue, v, "name two or more different results", "%s", rowPlace.ReplaceAllString(err.Error(), ""))
		}
	}
	return out
}

// rowKeys puts `reorders` and `shared_fields` on the propagator of a function: they stand beside what it moves, so the
// row needs `moves: none`, a move that no check covers, or `calls`. It reads the propagator that moves made. The parts
// of a row add up: the function reorders if one says so, and the shared fields are all those that are named.
func (lw *lowering) rowKeys(row *Row) {
	i := slices.IndexFunc(lw.rs.Propagators, func(p model.Propagator) bool { return p.Symbol == row.Name })
	for _, part := range row.Parts {
		for _, k := range []struct {
			key  string
			said bool
		}{{"reorders", part.Reorders}, {"shared_fields", len(part.SharedFields) > 0}} {
			if k.said && i < 0 {
				lw.no(part.Ref, k.key, "a function needs `moves: none`, a move that no check covers, or `calls` beside it")
			}
		}
		if i < 0 {
			continue
		}
		p := &lw.rs.Propagators[i]
		if part.Reorders && !p.Reorders {
			p.Reorders = true
			lw.join(&p.Provenance, part)
		}
		for _, f := range part.SharedFields {
			if !slices.Contains(p.SharedFields, f) {
				lw.join(&p.Provenance, part)
				p.SharedFields = append(p.SharedFields, f)
			}
		}
	}
}
