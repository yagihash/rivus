package main

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/packs"
)

// codeScope is the languages that the run can read, as -lang and the directory say: with "auto" every language that the
// directory holds, whether or not it is read in the end, so that nothing is asked here. A stream of IR does not say its
// language before it is read.
func (o *analyzeOpts) codeScope() builtin.Scope {
	if o.irFile != "" {
		return builtin.All
	}
	if o.lang != "" && o.lang != langAuto {
		return builtin.Only(splitLangs(o.lang)...)
	}
	if found := detectLangs(o.dir); len(found) > 0 {
		return builtin.Only(found...)
	}
	return builtin.Only(langGo)
}

// coverScope widens c.scope to what the user's files and the flags are about. A name of a flag that does not say its
// language (no "/") makes it all: it names the pack of every language that has one. So does a lang/name that no pack of
// the scope has: it is a pack of another language, or an error that lists the packs there are.
func (c *common) coverScope(users []userFile) error {
	if c.allPacks {
		c.scope = builtin.All
	}
	files := make([]modelfile.File, len(users))
	for i, u := range users {
		files[i] = modelfile.File{Name: u.path, Data: u.data}
	}
	c.scope = c.scope.Cover(files)
	if c.scope == builtin.All {
		return nil
	}
	all, err := loadShippedPacks(c.scope)
	if err != nil {
		return err
	}
	for _, name := range slices.Concat(c.packRefs(), c.rulesExclude) {
		anyLanguage := !strings.Contains(strings.TrimPrefix(name, packs.Prefix), "/")
		if anyLanguage || !slices.ContainsFunc(all, func(p *packs.Pack) bool { return p.Named(name) }) {
			c.scope = builtin.All
		}
	}
	return nil
}
