package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/report"
)

// findModulesNotIncluded puts on p the modules under the directory that its load left out. When that cannot be told, it
// is said, so that no list is not read as none left out.
func (c *common) findModulesNotIncluded(p *gossa.Program, patterns []string) {
	env, err := c.goEnv()
	if err == nil {
		ctx := context.Background()
		if c.memStop != nil {
			ctx = c.memStop.context()
		}
		p.ModulesNotIncluded, err = gossa.ModulesNotIncluded(ctx, c.dir, patterns, env, p.Initial)
	}
	if err != nil {
		sayf("rivus: whether a module under %s was left out is not known: %v\n", c.dir, err)
	}
}

// withModulesNotIncluded adds to u (nil: nothing else was unread) what l left out.
func withModulesNotIncluded(u *report.Unread, l *loaded) *report.Unread {
	if l.gossa == nil || len(l.gossa.ModulesNotIncluded) == 0 {
		return u
	}
	if u == nil {
		u = &report.Unread{Top: []report.UnreadPackage{}}
	}
	u.ModulesNotIncluded = l.gossa.ModulesNotIncluded
	return u
}

// noteModulesNotIncluded says on stderr, in one line, which modules were left out: how many, and the first few (the
// result has all of them).
func noteModulesNotIncluded(modules []ir.ModuleNotIncluded, untrusted bool) {
	if len(modules) == 0 {
		return
	}
	const shown = 3
	var names []string
	for _, m := range modules[:min(shown, len(modules))] {
		names = append(names, m.Dir)
	}
	if n := len(modules) - shown; n > 0 {
		names = append(names, fmt.Sprintf("and %d more", n))
	}
	how := "add them to a go.work, or run rivus in each of them"
	if untrusted {
		how = "run rivus in each of them (-untrusted follows no go.work)"
	}
	sayf("rivus: %d Go module(s) under the directory are not included in the analysis: %s; %s; see summary.unread.modules_not_included\n",
		len(modules), strings.Join(names, ", "), how)
}
