package main

import (
	"fmt"
	"strings"

	"github.com/yagihash/rivus/internal/frontend/gossa"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/report"
)

// noteUnread says on stderr which packages were read and not built (u counts them, loadErrors says why), for every command
// that has to tell it.
func (o *analyzeOpts) noteUnread(u *report.Unread, loadErrors []ir.LoadError) {
	if u != nil {
		noteModulesNotIncluded(u.ModulesNotIncluded, o.untrusted)
	}
	if u == nil || u.Packages == 0 {
		return
	}
	// the exit code stays 0 (a flag for it is a decision of its own): a result without the packages that
	// did not build must not look like the analysis of all of them
	names := make([]string, 0, 3)
	for i, p := range u.Top {
		if i == 3 {
			break
		}
		names = append(names, fmt.Sprintf("%s (%d)", p.Package, p.Functions))
	}
	// the kinds that have a sentence of their own below: the sentence about a type error is not about them
	specific := func(why string) bool {
		for _, pre := range []string{ir.DependencyNotAllowedPrefix, ir.DependencyNotLinkedPrefix, ir.DependencyNotReadPrefix, ir.PackageConfigMissingPrefix, ir.PackageConfigOldPrefix} {
			if strings.HasPrefix(why, pre) {
				return true
			}
		}
		return false
	}
	allSpecific := len(u.Top) == u.Packages
	for _, p := range u.Top {
		allSpecific = allSpecific && specific(p.Why)
	}
	if !allSpecific {
		sayf("rivus: %d package(s) or file(s) were read and not built (a type error in them or in a package they import), or read on a syntax tree that the analyzer recovered (a syntax error: a declaration may be missing); %d function(s) of them are not analysed: %s; see summary.unread\n",
			u.Packages, u.Functions, strings.Join(names, ", "))
	}
	for _, p := range u.Top {
		if strings.HasPrefix(p.Why, ir.PackageConfigMissingPrefix) || strings.HasPrefix(p.Why, ir.PackageConfigOldPrefix) {
			sayf("rivus: the Dart package %s is not prepared (package_config.json is not there, or old): the imports of other packages do not resolve, so its dependencies are not read; run `dart pub get` in it (rivus does not run it); see summary.unread\n", p.Package)
			break
		}
	}
	for _, p := range u.Top {
		if strings.HasPrefix(p.Why, ir.DependencyNotAllowedPrefix) {
			sayf("rivus: a dependency (%s) is outside the places that are trusted (the project, the pub cache, the SDKs), so it is not read and its functions are not analysed; -allow-deps-under <its parent directory> reads it\n", p.Package)
			break
		}
	}
	// one line for each import (a file may have several), from load_errors: summary.unread keeps only the top ten
	for _, e := range loadErrors {
		if e.Unread && strings.HasPrefix(e.Message, ir.DependencyNotReadPrefix) {
			sayf("rivus: %s imports a file by a relative path or a file: URI (%s), which is not read, so the calls to it are not followed; import it by a package: URI; see summary.unread\n", e.Package, notReadImport(e.Message))
		}
	}
	for _, p := range u.Top {
		if strings.HasPrefix(p.Why, ir.DependencyNotLinkedPrefix) {
			sayf("rivus: a dependency (%s) is not read as the calls to it name it (not resolved to a package: URI, or another version of it is read in the same tree), so its functions are not analysed; point -C at one package, or run `dart pub get` in each package\n", p.Package)
			break
		}
	}
	noteOldGo(&o.common, loadErrors)
}

// noteOldGo says on stderr that the `go` on PATH, or the Go that rivus was built with, is older than the module of c asks for, when that is why the load that
// ended in errs failed. It says nothing otherwise, nor when the environment of -untrusted cannot be had: no go command
// runs without it.
func noteOldGo(c *common, errs []ir.LoadError) {
	env, err := c.goEnv()
	if err != nil {
		return
	}
	messages := make([]string, len(errs))
	for i, e := range errs {
		messages[i] = e.Message
	}
	g, ok := gossa.OldGoFor(c.dir, env, messages)
	switch {
	case ok && g.Built:
		sayf("rivus: this rivus was built with %s, older than the %s that %s asks for, so packages were not read: use a rivus built with go %s or later\n",
			g.Have, g.Need, g.File, strings.TrimPrefix(g.Need, "go"))
	case ok:
		sayf("rivus: the go command on PATH is %s, older than the %s that %s asks for, so packages were not read: put go %s or later on PATH\n",
			g.Have, g.Need, g.File, strings.TrimPrefix(g.Need, "go"))
	}
}
