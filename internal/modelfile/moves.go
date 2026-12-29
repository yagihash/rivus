package modelfile

import (
	"errors"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
)

// Flow is one item of `moves`: the value at From comes out at To. The other keys say how.
type Flow struct {
	From, To          Position
	Alias             bool   // To is the same storage as From
	KeepShape         bool   // what is below From stays below To
	ThroughPointer    bool   // of KeepShape: a pointer argument is read through
	SameShape         bool   // To is of the type of From
	SameShapeIfTarget bool   // SameShape where the argument is of the type that To points to
	IntoHeld          bool   // what the variable at To holds is written too
	Bare              bool   // only what is at From itself, not what is below it
	Channel           bool   // To is written through a handle
	ErrorOperands     string // bare, parts or "": which errors among the arguments count
	Approximate       string // why the flow is a guess; "" for a flow that is certain
}

// NumericFlow is one item of `numeric_moves`: a flow that carries what a number is made of. It applies to the analysis
// of numbers only.
type NumericFlow struct {
	From, To    Position
	Approximate string
}

func (f Flow) row() model.Flow {
	return model.Flow{From: f.From.Text, To: f.To.Text, Alias: f.Alias, KeepShape: f.KeepShape, ThroughPointer: f.ThroughPointer,
		IntoHeld:  f.IntoHeld,
		SameShape: f.SameShape, SameShapeIfTarget: f.SameShapeIfTarget, Bare: f.Bare, Channel: f.Channel,
		ErrorOperands: f.ErrorOperands, Approximate: f.Approximate}
}

func (r *reader) moves(v *yaml.Node) Moves {
	m := Moves{Line: v.Line}
	if v.Kind == yaml.ScalarNode && v.Value == "none" {
		m.None = true
		return m
	}
	var rows []model.Flow
	for _, n := range r.list(v, "moves", true) {
		if n.Kind == yaml.ScalarNode && n.Value == "none" {
			r.errorf(CodeMovesConflict, n, "write `moves: none` alone, or a list of flows", "`none` is in a list of flows")
			continue
		}
		o, ok := r.object(n, "a flow")
		if !ok {
			continue
		}
		before := len(r.errs)
		var f Flow
		f.From, f.To = r.ends(o)
		f.Alias = o.flag("alias")
		f.KeepShape = o.flag("keep_shape")
		f.ThroughPointer = o.flag("through_pointer")
		f.IntoHeld = o.flag("into_held")
		if f.IntoHeld && r.language != "go" {
			r.errorf(CodeKeyConflict, n, "take it out", "%q is for Go only", "into_held")
		}
		f.SameShape = o.flag("same_shape")
		f.SameShapeIfTarget = o.flag("same_shape_if_target")
		f.Bare = o.flag("bare")
		f.Channel = o.flag("channel")
		f.ErrorOperands = r.oneOf(o.get("error_operands"), "error_operands", kindWord, model.ErrorOperandsBare, model.ErrorOperandsParts)
		f.Approximate = o.text("approximate", kindFree)
		o.done()
		if len(r.errs) == before {
			row := f.row()
			// a flow that starts at what a writer holds goes with the same keys as one from the writer itself
			row.From = strings.TrimSuffix(row.From, model.ContentSuffix)
			if err := model.ValidateFlows(append(rows, row), "row"); err != nil {
				r.conflict(n, err)
			} else {
				rows = append(rows, row)
			}
		}
		m.Flows = append(m.Flows, f)
	}
	return m
}

func (r *reader) numericMoves(v *yaml.Node) []NumericFlow {
	var out []NumericFlow
	for _, n := range r.list(v, "numeric_moves", true) {
		o, ok := r.object(n, "a numeric flow")
		if !ok {
			continue
		}
		before := len(r.errs)
		var f NumericFlow
		f.From, f.To = r.ends(o)
		f.Approximate = o.text("approximate", kindFree)
		o.done()
		if len(r.errs) == before {
			row := Flow{From: f.From, To: f.To, Approximate: f.Approximate}.row()
			if err := model.ValidateFlows([]model.Flow{row}, "row"); err != nil {
				r.conflict(n, err)
			}
		}
		out = append(out, f)
	}
	return out
}

// ends reads the `from` and `to` of a flow.
func (r *reader) ends(o *object) (from, to Position) {
	if p := r.position(o.need("from"), "from", slotFrom); p != nil {
		from = *p
	}
	if p := r.position(o.need("to"), "to", slotTo); p != nil {
		to = *p
	}
	return from, to
}

// rowPlace is the place that a check of package model puts before what it says.
var rowPlace = regexp.MustCompile(`^row[.: ]+`)

// conflict reports what a check of package model says about the keys of the item at n. The check names the item by its
// place in a list of its own; the line says it here.
func (r *reader) conflict(n *yaml.Node, err error) {
	var text string
	if refused := (*model.Refusal)(nil); errors.As(err, &refused) {
		text = fileWords.sentence(refused)
	} else {
		text = rowPlace.ReplaceAllString(err.Error(), "")
	}
	r.errorf(CodeKeyConflict, n, "keep the keys that go together", "%s", text)
}
