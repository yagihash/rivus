package main

import (
	"strings"

	"go.yaml.in/yaml/v4"
)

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
