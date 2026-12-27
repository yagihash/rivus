package modelfile

import (
	"errors"
	"reflect"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
)

// Call is one item of `calls`: the function calls a function that it is given, or a method of its receiver's trait, with
// what it was given.
type Call struct {
	FunctionAt *Position // one of FunctionAt and Method
	Method     string
	With       []*Position // by parameter of what is called; nil leaves a parameter empty
	Params     *int        // the number of parameters of what is called, where it is said
	ReturnTo   *Position   // where what it returns goes
	Mode       string      // call, go, defer or "" (not said: call)
	CheckedBy  string      // cell or ""
}

func (c Call) name() string {
	if c.FunctionAt != nil {
		return "of " + c.FunctionAt.Text
	}
	return "of the method " + c.Method
}

func (c Call) row() model.CallRow {
	row := model.CallRow{Method: c.Method, Params: c.Params, Mode: c.Mode, CheckedBy: c.CheckedBy}
	if c.FunctionAt != nil {
		row.Fn = c.FunctionAt.Text
	}
	if c.ReturnTo != nil {
		row.Ret = c.ReturnTo.Text
	}
	for _, p := range c.With {
		text := ""
		if p != nil {
			text = p.Text
		}
		row.With = append(row.With, text)
	}
	return row
}

// CallKey is the key under which an item of `calls` says what a row of calls of package model says by key, false where
// no key of an item says it.
func CallKey(key string) (string, bool) {
	switch key {
	case "fn":
		key = "function_at"
	case "ret":
		key = "return_to"
	}
	for f := range reflect.TypeFor[Call]().Fields() {
		if keyName(f.Name) == key {
			return key, true
		}
	}
	return "", false
}

// The words of package model for the keys of a row of calls, as they are written here.
var callKeys = strings.NewReplacer("fn (", "function_at (", ".fn:", ".function_at:", "a row of fn ", "a row of function_at ",
	"or flows that say", "or moves that say", "ret needs", "return_to needs", "leave ret out", "leave return_to out", ".ret:", ".return_to:", "ret, throw, writes and mode are", "return_to and mode are")

// calls reads the `calls` of a row whose flows are flows.
func (r *reader) calls(v *yaml.Node, flows []Flow) []Call {
	var carried []model.Flow
	for _, f := range flows {
		carried = append(carried, f.row())
	}
	var out []Call
	var rows []model.CallRow
	for _, n := range r.list(v, "calls", true) {
		before := len(r.errs)
		c, ok := r.call(n)
		if !ok {
			continue
		}
		if len(r.errs) == before {
			if err := model.ValidateCalls(carried, append(rows, c.row()), "row"); err != nil {
				r.conflict(n, errors.New(callKeys.Replace(err.Error())))
			} else {
				rows = append(rows, c.row())
			}
		}
		out = append(out, c)
	}
	return out
}

func (r *reader) call(n *yaml.Node) (Call, bool) {
	o, ok := r.object(n, "a call")
	if !ok {
		return Call{}, false
	}
	c := Call{}
	c.FunctionAt = r.position(o.get("function_at"), "function_at", slotCallFunction)
	if v := o.get("method"); v != nil {
		if s, ok := r.str(v, "method"); ok {
			if identLen(s) != len(s) {
				r.errorf(CodeValue, v, "write the name of the method", "method %q is not a name", s)
			}
			c.Method = s
		}
	}
	if v := o.get("with"); v != nil {
		c.With = r.callWith(v)
	}
	if v := o.get("params"); v != nil {
		i, err := strconv.Atoi(v.Value)
		if v.Kind != yaml.ScalarNode || v.Tag != "!!int" || err != nil || i < 0 {
			r.errorf(CodeValue, v, "write the number of parameters: 0 or more", "params %q is not a number of parameters", v.Value)
		} else {
			c.Params = &i
		}
	}
	c.ReturnTo = r.position(o.get("return_to"), "return_to", slotCallReturn)
	c.Mode = r.oneOf(o.get("mode"), "mode", model.CallModeCall, model.CallModeGo, model.CallModeDefer)
	c.CheckedBy = r.oneOf(o.get("checked_by"), "checked_by", model.CallsCheckedByCell)
	o.done()
	return c, true
}

// callWith reads `with`: positions in the order of the parameters, or `{param: N, from: position}` items. Which of the
// two shapes it is, and what a shape takes, is model.WithList.
func (r *reader) callWith(v *yaml.Node) []*Position {
	var list model.WithList
	if err := list.UnmarshalYAML(v); err != nil {
		why := err.Error()
		if _, rest, ok := strings.Cut(why, ": "); ok && strings.HasPrefix(why, "line ") {
			why = rest
		}
		r.errorf(CodeValue, v, "write `[argN, ...]` or `[{param: N, from: argN}, ...]`", "%s", why)
		return nil
	}
	out := make([]*Position, len(list))
	for i, item := range v.Content {
		at, n := i, item
		if item.Kind == yaml.MappingNode {
			for k := 0; k+1 < len(item.Content); k += 2 {
				switch item.Content[k].Value {
				case "param":
					_ = item.Content[k+1].Decode(&at) // as WithList read it: it is a number from 0 to 31
				case "from":
					n = item.Content[k+1]
				}
			}
			if list[at] == "" {
				continue
			}
		}
		out[at] = r.position(n, "with", slotCallWith)
	}
	return out
}
