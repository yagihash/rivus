package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/frontend/goir"
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/model/builtin"
	"github.com/yagihash/rivus/internal/modelfile"
	"github.com/yagihash/rivus/internal/packs"
	"github.com/yagihash/rivus/internal/report"
)

// userFile is a rule file of -rules or of the project.
type userFile struct {
	path    string
	data    []byte
	project bool
}

// layeredRules are the rule sets that the user's files change: they are layered with what rivus ships,
// so that they can add to it, take from it and replace it.
type layeredRules struct {
	standard []*model.RuleSet
	packs    map[string]*model.RuleSet // by ref: the packs in use
	users    map[string]*model.RuleSet // by path
	// signatures are the entries that write a `signature`, by the paths of their files.
	signatures []modelfile.SignatureRow
}

// layerer is what of the flags a layering reads. A type of its own, with no way back to the options: it is held by what
// the options hold (ruleBundles.relayer), and a pointer back would make rivus's own summaries of them recursive.
type layerer struct {
	scope                  builtin.Scope
	noBuiltin, noBuiltinSS bool
	excluded               []string // the packs that -rules-exclude names, as builtin:ref
	// mismatched are the entries to leave out for their signature (modelfile.Options.Mismatched).
	mismatched map[modelfile.Signed]bool
}

// bundle puts the rule sets of a reading together: the built-in ones, the packs, the user's, then tail. With layered
// (nil: no user's file), the sets are what the layering made of them.
func (l layerer) bundle(layered *layeredRules, packSets []*model.RuleSet, users []userFile, tail []*model.RuleSet) (*ruleBundles, error) {
	bundles := &ruleBundles{warned: map[string]bool{}}
	if !l.noBuiltin {
		var b []*model.RuleSet
		var err error
		if layered != nil {
			b = layered.standard
		} else {
			if b, err = l.scope.Load(); err != nil {
				return nil, err
			}
			if l.noBuiltinSS {
				leaveOutSourcesSinks(b)
			}
		}
		bundles.add(model.FromBuiltin, b...)
	}
	bundles.add(model.FromPack, packSets...)
	for _, u := range users {
		rs := layered.users[u.path]
		rs.Project = u.project
		from := model.FromUser
		if u.project {
			from = model.FromProject
		}
		bundles.add(from, rs)
	}
	bundles.all = append(bundles.all, tail...)
	if layered != nil {
		bundles.signatures = layered.signatures
	}
	return bundles, nil
}

func leaveOutSourcesSinks(sets []*model.RuleSet) {
	for i, rs := range sets {
		sets[i] = rs.WithoutSourcesSinks()
	}
}

// packSets are the sets that the layering made of the packs of these refs, in their order.
func (y *layeredRules) packSets(refs []string) []*model.RuleSet {
	out := make([]*model.RuleSet, 0, len(refs))
	for _, ref := range refs {
		out = append(out, y.packs[ref])
	}
	return out
}

// layerUser layers the user's files with the standard files and the packs in use (nil: there is no
// such file). The error of a file of the project does not quote it.
func (l layerer) layerUser(files []userFile, inUse []string) (*layeredRules, error) {
	if len(files) == 0 {
		return nil, nil
	}
	// what is wrong with the flags is not an error of a file, and is said as it is
	all, err := loadShippedPacks(l.scope)
	if err != nil {
		return nil, err
	}
	out, err := l.layer(files, all, inUse)
	if err == nil {
		return out, nil
	}
	i := slices.IndexFunc(files, func(f userFile) bool { return f.project })
	if i < 0 {
		return nil, err
	}
	// an error that the other files have without the project's cannot quote one of those
	others := slices.DeleteFunc(slices.Clone(files), func(f userFile) bool { return f.project })
	if len(others) > 0 {
		if _, err := l.layer(others, all, inUse); err != nil {
			return nil, err
		}
	}
	// the file and the line of the first error in a file of the project, else its first file without a line
	path, at := files[i].path, errors.New("") // no line
	var errs modelfile.Errors
	errors.As(err, &errs)
	for _, e := range errs {
		if slices.ContainsFunc(files, func(f userFile) bool { return f.project && f.path == e.File }) {
			path, at = e.File, fmt.Errorf("line %d", e.Line)
			break
		}
	}
	return nil, projectRuleError(path, at)
}

// composed is the layering of the user's files with what rivus ships.
type composed struct {
	y      builtin.Layering
	used   []string                 // the files of the packs in use
	number func(path string) string // the name of a user's file in the layering
	back   *strings.Replacer        // puts the paths back in what names a file by its number
}

// compose layers the files, the packs of inUse among what rivus ships.
func (l layerer) compose(files []userFile, all []*packs.Pack, inUse []string) (composed, error) {
	o := modelfile.Options{NoBundledSourcesSinks: l.noBuiltinSS, Mismatched: l.mismatched}
	var used []string
	var models []*modelfile.Parsed
	for _, p := range all {
		models = append(models, p.Model())
		switch {
		case slices.Contains(inUse, p.Ref()):
			used = append(used, p.File())
		case l.noBuiltin || slices.ContainsFunc(l.excluded, p.Named): // -no-builtin-rules loads no pack by itself
			o.Excluded = append(o.Excluded, modelfile.FileID{Name: p.File(), Bundled: true})
		default:
			o.NotLoaded = append(o.NotLoaded, p.File())
		}
	}
	if l.noBuiltin {
		// the standard rule file stays in the layering: the packs in use take their sinks from it
		standard, err := builtin.StandardModels()
		if err != nil {
			return composed{}, err
		}
		o.Excluded = append(o.Excluded, standard...)
	}
	// The layering knows a file by a number, not by its path: what it makes is every rule set of the run, and with a path
	// that a flag gave in it, the flag's value would be in all of them in rivus's own summaries. The numbers are in the
	// order of the paths, which is the order the layering puts files in.
	paths := make([]string, len(files))
	for i, f := range files {
		paths[i] = f.path
	}
	slices.Sort(paths)
	paths = slices.Compact(paths)
	number := func(path string) string {
		i, _ := slices.BinarySearch(paths, path)
		return fmt.Sprintf("#file%06d", i)
	}
	var input []modelfile.File
	var pairs []string // each number, then its path
	for _, f := range files {
		input = append(input, modelfile.File{Name: number(f.path), Data: f.data})
		pairs = append(pairs, number(f.path), f.path)
	}
	back := strings.NewReplacer(pairs...)
	y, err := l.scope.LayerPacks(models, input, o)
	if err != nil {
		return composed{}, withPaths(err, back)
	}
	return composed{y, used, number, back}, nil
}

// stdTable is what the functions of the standard library call of what they are given, as the user's files make it. The
// Go extractor reads the shipped rows whatever the flags leave out, so the layering it takes the changes from has all of
// them in: with -no-builtin-rules too, a `cancel` or a row of the user's changes the edges.
func stdTable(scope builtin.Scope, files []userFile, inUse []string, mismatched map[modelfile.Signed]bool) (*goir.StdTable, error) {
	all, err := loadShippedPacks(scope)
	if err != nil {
		return nil, err
	}
	c, err := layerer{scope: scope, mismatched: mismatched}.compose(files, all, inUse)
	if err != nil {
		return nil, err
	}
	lang := string(ir.LangGo)
	return goir.LayeredStdTable(func(symbol string) goir.StdRow {
		out := goir.StdRow{Cancelled: c.y.Cancelled(lang, symbol)}
		if row := c.y.FunctionRow(lang, symbol); row != nil {
			out.Calls = row.CallRows()
		}
		return out
	}), nil
}

// stubForms says how a stub for a function is written (report.Coverage), from the rows of the files of a run with the
// packs of inUse.
func (l layerer) stubForms(files []userFile, inUse []string) (report.StubForms, error) {
	all, err := loadShippedPacks(l.scope)
	if err != nil {
		return nil, err
	}
	c, err := l.compose(files, all, inUse)
	if err != nil {
		return nil, err
	}
	return func(lang ir.Lang, function string, to []string) report.StubForm {
		row := c.y.FunctionRow(string(lang), function)
		if row == nil {
			return report.StubFunction
		}
		switch none, replaceable := row.MovesNone(); {
		case replaceable:
			return report.StubFunction
		case none:
			return report.StubNothing
		case row.ChecksPartOf(string(lang), to):
			return report.StubChecked
		}
		return report.StubExtend
	}, nil
}

func (l layerer) layer(files []userFile, all []*packs.Pack, inUse []string) (*layeredRules, error) {
	out := &layeredRules{packs: map[string]*model.RuleSet{}, users: map[string]*model.RuleSet{}}
	c, err := l.compose(files, all, inUse)
	if err != nil {
		return nil, err
	}
	y, used, number, back := c.y, c.used, c.number, c.back
	for _, row := range y.Signatures() {
		row.File.Name = back.Replace(row.File.Name)
		out.signatures = append(out.signatures, row)
	}
	if !l.noBuiltin {
		if out.standard, err = y.Load(); err != nil {
			return nil, withPaths(err, back)
		}
		if l.noBuiltinSS {
			leaveOutSourcesSinks(out.standard)
		}
	}
	for _, name := range used {
		rs, err := y.RuleSet(name)
		if err != nil {
			return nil, withPaths(err, back)
		}
		if l.noBuiltinSS {
			rs = rs.WithoutSourcesSinks()
		}
		out.packs[rs.Pack.Ref()] = rs
	}
	for _, f := range files {
		rs, err := y.UserRuleSet(number(f.path))
		if err != nil {
			return nil, withPaths(err, back)
		}
		restorePaths(rs, back)
		rs.Removals = y.Removals(number(f.path))
		rs.ByExtends = y.RulesByExtends(number(f.path))
		rs.ByNames = y.RulesByNames(number(f.path))
		rs.Unreceived = y.Unreceived(number(f.path))
		rs.Idle = y.Idle(number(f.path))
		if l.noBuiltinSS {
			// the set holds what a shipped rule or row makes of the user's rows too; its name does not say "left out"
			rs = rs.WithoutSourcesSinks()
			rs.SourcesSinksLeftOut = false
		}
		out.users[f.path] = rs
	}
	// the items of already_checked name their file too, in whichever set the row that has them is
	for _, rs := range out.standard {
		restoreRowFiles(rs, back)
	}
	for _, rs := range out.packs {
		restoreRowFiles(rs, back)
	}
	for _, rs := range out.users {
		restoreRowFiles(rs, back)
	}
	return out, nil
}

// restorePaths puts the paths back where a user's set names its file: its origin, the name of a rule file, and the
// reason of a declaration that gives none of its own.
func restorePaths(rs *model.RuleSet, back *strings.Replacer) {
	rs.Name, rs.Origin = back.Replace(rs.Name), back.Replace(rs.Origin)
	for i := range rs.BodyReplaced {
		rs.BodyReplaced[i].Reason = back.Replace(rs.BodyReplaced[i].Reason)
	}
	for i := range rs.BodyReplacedTypes {
		rs.BodyReplacedTypes[i].Reason = back.Replace(rs.BodyReplacedTypes[i].Reason)
	}
}

// restoreRowFiles puts the paths back into what the sources and sinks of rs say of the file that says them: the place of
// a sink, the items of already_checked and the place of empty_when_received.
func restoreRowFiles(rs *model.RuleSet, back *strings.Replacer) {
	if rs == nil {
		return
	}
	for i := range rs.Sinks {
		rs.Sinks[i].Where = back.Replace(rs.Sinks[i].Where)
	}
	for i, s := range rs.Sources {
		rs.Sources[i].EmptyAt = back.Replace(s.EmptyAt)
		for _, items := range s.Guarantees {
			for i := range items {
				items[i].File = back.Replace(items[i].File)
			}
		}
	}
	restoreRowFiles(rs.ByExtends, back)
	restoreRowFiles(rs.ByNames, back)
}

// withPaths puts the paths of the user's files back into an error of the layering.
func withPaths(err error, back *strings.Replacer) error {
	var errs modelfile.Errors
	if !errors.As(err, &errs) {
		return errors.New(back.Replace(err.Error()))
	}
	out := make(modelfile.Errors, len(errs))
	for i, e := range errs {
		c := *e
		c.File, c.What = back.Replace(c.File), back.Replace(c.What)
		out[i] = &c
	}
	return out
}

// excludedPacks are the refs of the shipped packs that -rules-exclude names.
func excludedPacks(scope builtin.Scope, names []string) ([]string, error) {
	all, err := loadShippedPacks(scope)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range all {
		if slices.ContainsFunc(names, p.Named) {
			out = append(out, packs.Prefix+p.Ref())
		}
	}
	return out, nil
}
