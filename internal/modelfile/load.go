package modelfile

import (
	"bytes"
	"cmp"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model"
)

// File is a model file or a rule file to read.
type File struct {
	Name    string // the path, as errors show it
	Data    []byte
	Bundled bool // rivus embeds it: the caller says so, nothing in the file can
}

// Set is the files of one run.
type Set struct {
	Models []*Model
	Rules  []*RuleFile
}

// Load reads the files and checks them alone and then together. The error is an Errors with everything that is wrong;
// the checks between files are made only when every file reads, so that one broken file does not make others look wrong.
func Load(files []File) (*Set, error) {
	set := &Set{}
	var errs Errors
	var readers []*reader
	for _, f := range files {
		r := &reader{file: f.Name, bundled: f.Bundled}
		m, rf := r.read(f.Data)
		if m != nil {
			set.Models = append(set.Models, m)
		}
		if rf != nil {
			set.Rules = append(set.Rules, rf)
		}
		errs = append(errs, r.errs...)
		readers = append(readers, r)
	}
	if len(errs) == 0 {
		errs = check(set, readers)
	}
	if len(errs) > 0 {
		order := map[string]int{}
		for i, f := range files {
			order[f.Name] = i
		}
		slices.SortStableFunc(errs, func(a, b *Error) int {
			return cmp.Or(cmp.Compare(order[a.File], order[b.File]), cmp.Compare(a.Line, b.Line))
		})
		return nil, errs
	}
	return set, nil
}

// oldKeys are the top-level keys of the format that these files replace.
var oldKeys = []string{"ruleset", "sources", "sinks", "sanitizers", "propagators", "globals", "config_reads", "runs", "roles", "adopt_rules", "replaces_bodies", "verified_versions"}

// headerKeys are the other top-level keys that a file of the old format can start with. `rules` is one of the old format
// too, and not here: a rule file of the new format starts with it, and an old file never does.
var headerKeys = []string{"read_impls", "self_first", "pack", "origin", "body_replaced_packages", "body_replaced_types", "rejected", "deferred", "generator", "input", "decisions"}

var firstLineKey = regexp.MustCompile(`(?m)^([a-z_]+):`)

// OldFormat reports whether a file is of the format that these files replace, which its first top-level key alone says.
// Every other file is to be read by Load, which says what is wrong with it.
func OldFormat(data []byte) bool {
	var doc yaml.Node
	key := ""
	switch err := yaml.NewDecoder(bytes.NewReader(data)).Decode(&doc); {
	case err != nil:
		// a broken file of the old format keeps the error that its reader gives
		if m := firstLineKey.FindSubmatch(data); m != nil {
			key = string(m[1])
		}
	case len(doc.Content) == 1 && doc.Content[0].Kind == yaml.MappingNode && len(doc.Content[0].Content) > 0:
		key = doc.Content[0].Content[0].Value
	}
	return slices.Contains(oldKeys, key) || slices.Contains(headerKeys, key)
}

func (r *reader) read(data []byte) (*Model, *RuleFile) {
	doc, ok := r.document(data)
	if !ok {
		return nil, nil
	}
	if doc.Kind == yaml.MappingNode {
		for i := 0; i < len(doc.Content); i += 2 {
			if k := doc.Content[i]; slices.Contains(oldKeys, k.Value) {
				r.errorf(CodeOldFormat, k, "convert the file with the migration script, which writes a model file and a rule file", "%q is a key of the old rule-file format", k.Value)
				return nil, nil
			}
		}
	}
	// Nothing of the file is quoted until it has shown to be one of the two: it can be a link to anything.
	const fix = "start a model file with `model:`, a rule file with `rules:`"
	o, ok := r.object(doc, "the file")
	if !ok {
		return nil, nil
	}
	_, isModel := o.vals["model"]
	_, isRules := o.vals["rules"]
	switch {
	case isModel == isRules:
		r.errs = nil
		r.errorf(CodeMissingField, doc, fix, "the file is not one of a model file and a rule file")
		return nil, nil
	case isModel:
		return r.model(o), nil
	}
	return nil, r.rules(o)
}

var (
	yamlLine = regexp.MustCompile(`line (\d+)`)
	// the decoder quotes the name of an anchor, which is text of the file, and RedactValues keeps it
	yamlAnchor = regexp.MustCompile(`unknown anchor '.*'`)
)

// document is the one YAML document of a file.
func (r *reader) document(data []byte) (*yaml.Node, bool) {
	syntax := func(err error) {
		e := &Error{Code: CodeSyntax, File: r.file, Fix: "write one YAML document", What: model.RedactValues(err).Error()}
		e.What = yamlAnchor.ReplaceAllString(e.What, "unknown anchor '…'")
		if m := yamlLine.FindStringSubmatch(e.What); m != nil {
			e.Line, _ = strconv.Atoi(m[1])
		}
		e.What = strings.Join(strings.Fields(e.What), " ")
		r.errs = append(r.errs, e)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		if err == io.EOF {
			r.errorf(CodeSyntax, nil, "write one YAML document", "the file is empty")
		} else {
			syntax(err)
		}
		return nil, false
	}
	for {
		var next yaml.Node
		err := dec.Decode(&next)
		if err == io.EOF {
			break
		}
		if err != nil {
			syntax(err)
			return nil, false
		}
		if !(len(next.Content) == 1 && next.Content[0].Tag == "!!null") {
			r.errorf(CodeSyntax, &next, "put everything in one document, or in another file", "there is a second YAML document, which is not read")
			return nil, false
		}
	}
	if len(doc.Content) != 1 {
		r.errorf(CodeSyntax, nil, "write one YAML document", "the file is empty")
		return nil, false
	}
	if n := alias(doc.Content[0]); n != nil {
		r.errorf(CodeSyntax, n, "write the value out where it is used", "YAML aliases are not read")
		return nil, false
	}
	return doc.Content[0], true
}

// alias is the first alias of the tree: following one could go round for ever.
func alias(n *yaml.Node) *yaml.Node {
	if n.Kind == yaml.AliasNode {
		return n
	}
	for _, c := range n.Content {
		if a := alias(c); a != nil {
			return a
		}
	}
	return nil
}
