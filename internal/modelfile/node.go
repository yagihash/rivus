package modelfile

import (
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// reader walks the YAML of one file and collects what is wrong with it. The file is read by hand, not decoded into
// structs, so that every error has its line and a code.
type reader struct {
	file    string
	bundled bool
	errs    Errors
	refs    []labelRef
	// language is that of a model file; in one of Rust, `recv` is read as arg0 (ReceiverAsArg0)
	language string
	// judged are the values that str has judged, by their nodes
	judged map[*yaml.Node]valueKind
}

func (r *reader) errorf(code Code, n *yaml.Node, fix, format string, args ...any) {
	line := 0
	if n != nil {
		line = n.Line
	}
	r.errs = append(r.errs, &Error{Code: code, File: r.file, Line: line, What: fmt.Sprintf(format, args...), Fix: fix})
}

// object is a mapping being read. done reports the keys that nothing asked for.
type object struct {
	r     *reader
	node  *yaml.Node
	what  string
	keys  []*yaml.Node
	vals  map[string]*yaml.Node
	asked []string
}

func (r *reader) object(n *yaml.Node, what string) (*object, bool) {
	if n.Kind != yaml.MappingNode {
		r.errorf(CodeValue, n, "write it as `key: value` lines or `{key: value}`", "%s is not a mapping", what)
		return nil, false
	}
	o := &object{r: r, node: n, what: what, vals: map[string]*yaml.Node{}}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k := n.Content[i]
		if _, ok := o.vals[k.Value]; ok {
			r.errorf(CodeSyntax, k, "keep one of the two", "the key %q is written twice in %s", k.Value, what)
			continue
		}
		o.vals[k.Value] = n.Content[i+1]
		o.keys = append(o.keys, k)
	}
	return o, true
}

// get is the value of key, or nil.
func (o *object) get(key string) *yaml.Node {
	o.asked = append(o.asked, key)
	return o.vals[key]
}

// keyLine is the line that key is written on, or 0.
func (o *object) keyLine(key string) int {
	for _, k := range o.keys {
		if k.Value == key {
			return k.Line
		}
	}
	return 0
}

// need is get for a key that has to be there.
func (o *object) need(key string) *yaml.Node {
	v := o.get(key)
	if v == nil {
		o.r.errorf(CodeMissingField, o.node, fmt.Sprintf("add `%s:`", key), "%s has no %q", o.what, key)
	}
	return v
}

// text is the string of a key that may be left out.
func (o *object) text(key string, kind valueKind) string {
	if v := o.get(key); v != nil {
		s, _ := o.r.str(v, key, kind)
		return s
	}
	return ""
}

// needText is text for a key that has to be there.
func (o *object) needText(key string, kind valueKind) (string, *yaml.Node) {
	if v := o.need(key); v != nil {
		if s, ok := o.r.str(v, key, kind); ok {
			return s, v
		}
	}
	return "", nil
}

// isBool says whether the node is true or false, and isTrue whether it is true.
func isBool(v *yaml.Node) bool { return v.Kind == yaml.ScalarNode && v.Tag == "!!bool" }

func isTrue(v *yaml.Node) bool { return isBool(v) && strings.EqualFold(v.Value, "true") }

func (o *object) flag(key string) bool {
	v := o.get(key)
	if v == nil {
		return false
	}
	if !isBool(v) {
		o.r.errorf(CodeValue, v, "write true or false", "%q is not true or false", key)
		return false
	}
	return isTrue(v)
}

// done reports every key that was not asked for.
func (o *object) done() {
	for _, k := range o.keys {
		if !slices.Contains(o.asked, k.Value) {
			o.r.errorf(CodeUnknownField, k, "the keys here are "+strings.Join(o.asked, ", "), "%s has no key %q", o.what, k.Value)
		}
	}
}

// refuse is an error for a key that the object must not have. done does not report it again, nor list it as a key.
func (o *object) refuse(key, fix, format string, args ...any) {
	i := slices.IndexFunc(o.keys, func(k *yaml.Node) bool { return k.Value == key })
	if i < 0 {
		return
	}
	o.r.errorf(CodeUnknownField, o.keys[i], fix, format, args...)
	o.keys = slices.Delete(o.keys, i, i+1)
}

// str is a scalar with something in it and no space around it. A value that can never meet anything (unmatchable) is an
// error, and is returned all the same, so that the rest of its row is read.
func (r *reader) str(n *yaml.Node, what string, kind valueKind) (string, bool) {
	if n.Kind != yaml.ScalarNode || n.Tag == "!!null" {
		r.errorf(CodeValue, n, "write one value", "%q is not a single value", what)
		return "", false
	}
	if n.Value == "" || n.Value != strings.TrimSpace(n.Value) || printable(n.Value) != n.Value {
		r.errorf(CodeValue, n, "write a value with no space around it and no control character", "%q is empty, or has a space or a control character that does not belong: %q", what, n.Value)
		return "", false
	}
	if r.judged == nil {
		r.judged = map[*yaml.Node]valueKind{}
	}
	r.judged[n] = kind
	if why, fix := unmatchable(kind, r.language, n.Value); why != "" {
		r.errorf(CodeValue, n, fix, why, what, n.Value)
	}
	return n.Value, true
}

// list is the items of a list; nonEmpty makes an empty one an error.
func (r *reader) list(n *yaml.Node, what string, nonEmpty bool) []*yaml.Node {
	if n == nil {
		return nil
	}
	if n.Kind != yaml.SequenceNode {
		r.errorf(CodeValue, n, "write a list: `[a, b]` or `- a` lines", "%q is not a list", what)
		return nil
	}
	if nonEmpty && len(n.Content) == 0 {
		r.errorf(CodeEmptyList, n, "write at least one item, or leave the key out", "%q is an empty list", what)
	}
	return n.Content
}

func (r *reader) strings(n *yaml.Node, what string, kind valueKind) []string {
	var out []string
	for _, v := range r.list(n, what, true) {
		if s, ok := r.str(v, what, kind); ok {
			out = append(out, s)
		}
	}
	return out
}

// oneOf is str for a value of a fixed set.
func (r *reader) oneOf(n *yaml.Node, what string, kind valueKind, allowed ...string) string {
	if n == nil {
		return ""
	}
	before := len(r.errs)
	s, ok := r.str(n, what, kind)
	if len(r.errs) > before {
		return ""
	}
	if ok && !slices.Contains(allowed, s) {
		r.errorf(CodeValue, n, "write one of "+strings.Join(allowed, ", "), "%q cannot be %q", what, s)
		return ""
	}
	return s
}

// sideKey reports a key that only the other side may write, and says whether it may be read.
func (r *reader) sideKey(o *object, key string, bundledOnly bool) *yaml.Node {
	v := o.get(key)
	if v == nil || bundledOnly == r.bundled {
		return v
	}
	if bundledOnly {
		r.errorf(CodeBundledOnly, v, "take it out: it is for the files that rivus embeds", "%q is only for bundled files", key)
	} else {
		r.errorf(CodeUserOnly, v, "take it out: a bundled file writes its rows and rules whole", "%q is only for a user's files", key)
	}
	return nil
}

// userOnly refuses an item that changes what other files say when it is in a bundled file: rivus ships what it means.
func (r *reader) userOnly(o *object, kind string) bool {
	if !r.bundled || (kind != "extend" && kind != "cancel") {
		return false
	}
	r.errorf(CodeUserOnly, o.node, "change the bundled row itself", "`%s` is only for your own files", kind)
	return true
}
