// Command modelconv writes the rule files that rivus embeds as model files of package modelfile, and one rule file
// for their sinks.
// It is a one-off for moving to the new format. The output is committed, in the directories of places.go, and rivus
// reads what it ships from there.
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
	"slices"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/packs"
)

func main() {
	root := flag.String("root", "", "the root of the repository to write the model files in")
	flag.Parse()
	if *root == "" {
		fmt.Fprintln(os.Stderr, "modelconv: -root is required")
		os.Exit(2)
	}
	if err := run(*root); err != nil {
		fmt.Fprintln(os.Stderr, "modelconv:", err)
		os.Exit(1)
	}
}

// bundled is every rule file that rivus embeds and converts.
func bundled() ([]*model.RuleSet, error) {
	sets, err := builtin.LoadRuleFiles()
	if err != nil {
		return nil, err
	}
	packed, err := packs.LoadRuleFiles()
	if err != nil {
		return nil, err
	}
	return append(sets, packed...), nil
}

// conversion is the converted files, by their paths from the root of the repository, and what of the embedded files
// is not in them.
type conversion struct {
	files map[string][]byte
	left  counts
	said  comments
}

func generate() (conversion, error) {
	out := conversion{files: map[string][]byte{}, left: counts{}}
	sets, err := bundled()
	if err != nil {
		return out, err
	}
	var all []*converted
	for _, rs := range sets {
		c, err := convert(rs)
		if err != nil {
			return out, err
		}
		source, err := ruleSource(c.name)
		if err != nil {
			return out, err
		}
		got, err := c.copyComments(source)
		if err != nil {
			return out, err
		}
		out.said.add(got)
		out.files[placeOf(c.name)] = c.data
		out.left.add(c.left)
		all = append(all, c)
	}
	rules, err := ruleFile(all)
	if err != nil {
		return out, err
	}
	out.files[rulesDir+"/"+rules.Name] = rules.Data
	return out, nil
}

func run(root string) error {
	made, err := generate()
	if err != nil {
		return err
	}
	if err := write(root, made.files); err != nil {
		return err
	}
	for _, k := range slices.Sorted(maps.Keys(made.left)) {
		fmt.Printf("not converted: %s: %d\n", k, made.left[k])
	}
	for _, place := range made.said.lost {
		fmt.Printf("comment not copied: %s\n", place)
	}
	fmt.Printf("comment lines: %d, copied: %d, not copied: %d\n", made.said.total, made.said.copied, made.said.total-made.said.copied)
	return nil
}
