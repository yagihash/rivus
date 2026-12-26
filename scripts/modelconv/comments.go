package main

import (
	"cmp"
	"fmt"
	"reflect"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/packs"
)

// The comments of a rule file say why its rows are as they are. They are copied by pairs: the converter notes which part
// of the model file it made of each row (converter.note), and every comment of the row, wherever it stands in it, goes
// above that part. Nothing here depends on the kind of the row.

// rowRef is the row at index of a section of a rule file.
type rowRef struct {
	section string
	index   int
}

// outPath is a node of a model file: the keys and the indexes that lead to it.
type outPath []any

// note says that the current row (converter.from) is said by to: an entry, an item of facts or a path. The first note
// of a row stands.
func (c *converter) note(to any) {
	if _, ok := c.made[c.from]; !ok {
		c.made[c.from] = to
	}
}

// paths are the paths of what the rows were made into, in the doc that is written.
func (c *converter) paths(doc map[string]any) map[rowRef]outPath {
	at := map[uintptr]outPath{}
	for _, list := range []string{"entries", "facts"} {
		items, _ := doc[list].([]map[string]any)
		for i, item := range items {
			at[reflect.ValueOf(item).Pointer()] = outPath{list, i}
		}
	}
	out := map[rowRef]outPath{}
	for ref, to := range c.made {
		switch to := to.(type) {
		case outPath:
			out[ref] = to
		case map[string]any:
			out[ref] = at[reflect.ValueOf(to).Pointer()]
		}
	}
	return out
}

// comments is what became of the comment lines of a rule file.
type comments struct {
	total, copied int
	// lost are the places that have comments that were not copied: `file:line: n lines`, where line is that of the
	// commented key or row.
	lost []string
}

func (c *comments) add(o comments) {
	c.total += o.total
	c.copied += o.copied
	c.lost = append(c.lost, o.lost...)
}

// commented are the comment lines on one node.
type commented struct {
	line  int // of the node
	lines []string
}

// commentsIn are the comments of a node and of what is in it, in the order of the file.
func commentsIn(n *yaml.Node) []commented {
	var out []commented
	add := func(texts ...string) {
		var lines []string
		for _, text := range texts {
			for _, l := range strings.Split(text, "\n") {
				if l = strings.TrimSpace(l); strings.HasPrefix(l, "#") {
					lines = append(lines, l)
				}
			}
		}
		if lines != nil {
			out = append(out, commented{n.Line, lines})
		}
	}
	add(n.HeadComment, n.LineComment)
	for _, child := range n.Content {
		out = append(out, commentsIn(child)...)
	}
	add(n.FootComment)
	return out
}

// nodeAt is the node of the document at path, nil where there is none.
func nodeAt(doc *yaml.Node, path outPath) *yaml.Node {
	if len(path) == 0 || len(doc.Content) == 0 {
		return nil
	}
	n := doc.Content[0]
	for _, step := range path {
		var next *yaml.Node
		switch step := step.(type) {
		case string:
			for i := 0; i+1 < len(n.Content) && n.Kind == yaml.MappingNode; i += 2 {
				if n.Content[i].Value == step {
					next = n.Content[i+1]
				}
			}
		case int:
			if n.Kind == yaml.SequenceNode && step < len(n.Content) {
				next = n.Content[step]
			}
		}
		if next == nil {
			return nil
		}
		n = next
	}
	return n
}

// keyAt is the node of the key of the top mapping of the document, nil where it has no such key.
func keyAt(doc *yaml.Node, key string) *yaml.Node {
	top := doc.Content[0].Content
	for i := 0; i+1 < len(top); i += 2 {
		if top[i].Value == key {
			return top[i]
		}
	}
	return nil
}

// ruleSource is the text of a rule file that rivus embeds.
func ruleSource(name string) ([]byte, error) {
	if data, err := builtin.Source(name); err == nil {
		return data, nil
	}
	return packs.Source(name)
}

// copyComments writes the comments of source, the rule file that c was made of, into its model file. The comments of
// the file as a whole go to its head, those of a key of the file that the model file has too above that key, those of a section above the first row of it that was converted, and those of a
// row above what was made of it: rows that are joined keep each of theirs. What has nowhere to go is listed.
func (c *converted) copyComments(source []byte) (comments, error) {
	var from, to yaml.Node
	var got comments
	if err := yaml.Unmarshal(source, &from); err != nil {
		return got, fmt.Errorf("%s: %w", c.name, err)
	}
	if err := yaml.Unmarshal(c.data, &to); err != nil {
		return got, fmt.Errorf("%s: %w", c.name, err)
	}
	above := map[*yaml.Node][]string{}
	put := func(n *yaml.Node, found []commented) {
		for _, f := range found {
			got.total += len(f.lines)
			if n == nil {
				got.lost = append(got.lost, fmt.Sprintf("%s:%d: %d lines", c.name, f.line, len(f.lines)))
				continue
			}
			got.copied += len(f.lines)
			above[n] = append(above[n], f.lines...)
		}
	}
	// the comments that stand beside the document and its top mapping, not on anything in them
	root := from.Content[0]
	for _, n := range []yaml.Node{from, *root} {
		n.Content = nil
		put(&to, commentsIn(&n))
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		key, value := root.Content[i], root.Content[i+1]
		if value.Kind != yaml.SequenceNode {
			// above the same key where the model file has it, at its head where it has not
			put(cmp.Or(keyAt(&to, key.Value), &to), append(commentsIn(key), commentsIn(value)...))
			continue
		}
		rows := make([]*yaml.Node, len(value.Content))
		var first *yaml.Node
		for j := range value.Content {
			rows[j] = nodeAt(&to, c.made[rowRef{key.Value, j}])
			if first == nil {
				first = rows[j]
			}
		}
		section := *value
		section.Content = nil
		put(first, append(commentsIn(key), commentsIn(&section)...))
		for j, row := range value.Content {
			put(rows[j], commentsIn(row))
		}
	}
	for n, lines := range above {
		n.HeadComment = strings.Join(lines, "\n")
	}
	orderKeys(&to)
	data, err := yaml.Marshal(&to)
	if err != nil {
		return got, fmt.Errorf("%s: %w", c.name, err)
	}
	c.data = data
	return got, nil
}
