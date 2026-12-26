// Command modelconv writes the rule files that rivus embeds as model files of package modelfile, and one rule file
// for their sinks.
// It is a one-off for moving to the new format: its output is not committed.
//
// The comments of the rows go with what is made of them; those that are not copied are counted, with their places.
//
// What it cannot convert is counted by key and left out; the test beside it checks that nothing of the embedded files
// is, and that they mean the same after the conversion.
package main

import (
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/packs"
)

func main() {
	out := flag.String("out", "", "the directory to write the model files to")
	flag.Parse()
	if *out == "" {
		fmt.Fprintln(os.Stderr, "modelconv: -out is required")
		os.Exit(2)
	}
	if err := run(*out); err != nil {
		fmt.Fprintln(os.Stderr, "modelconv:", err)
		os.Exit(1)
	}
}

// bundled is every rule file that rivus embeds.
func bundled() ([]*model.RuleSet, error) {
	sets, err := builtin.Load()
	if err != nil {
		return nil, err
	}
	packed, err := packs.AllSets()
	if err != nil {
		return nil, err
	}
	return append(sets, packed...), nil
}

func run(dir string) error {
	sets, err := bundled()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	left := counts{}
	var said comments
	var all []*converted
	for _, rs := range sets {
		c, err := convert(rs)
		if err != nil {
			return err
		}
		source, err := ruleSource(c.name)
		if err != nil {
			return err
		}
		got, err := c.copyComments(source)
		if err != nil {
			return err
		}
		said.add(got)
		if err := os.WriteFile(filepath.Join(dir, c.name), c.data, 0o644); err != nil {
			return err
		}
		left.add(c.left)
		all = append(all, c)
	}
	rules, err := ruleFile(all)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, rules.Name), rules.Data, 0o644); err != nil {
		return err
	}
	for _, k := range slices.Sorted(maps.Keys(left)) {
		fmt.Printf("not converted: %s: %d\n", k, left[k])
	}
	for _, place := range said.lost {
		fmt.Printf("comment not copied: %s\n", place)
	}
	fmt.Printf("comment lines: %d, copied: %d, not copied: %d\n", said.total, said.copied, said.total-said.copied)
	return nil
}
