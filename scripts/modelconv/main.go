// Command modelconv writes rule files of the current format as model files of package modelfile, and rule files for
// their sinks: `modelconv gotests` does it for the rule files that Go tests write as strings.
//
// What it cannot convert is listed with its reason and left as it is.
package main

import (
	"fmt"
	"os"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/packs"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "gotests" {
		fmt.Fprintln(os.Stderr, "usage: modelconv gotests [-write] <file|dir|file:line>...")
		os.Exit(2)
	}
	os.Exit(goTestsCommand(os.Args[2:], os.Stdout, os.Stderr))
}

// shippedSets are the rule sets of the files that rivus ships, those of the packs too.
func shippedSets() ([]*model.RuleSet, error) {
	sets, err := builtin.Load()
	if err != nil {
		return nil, err
	}
	shipped, err := packs.Load()
	if err != nil {
		return nil, err
	}
	for _, p := range shipped {
		sets = append(sets, p.RuleSet())
	}
	return sets, nil
}
