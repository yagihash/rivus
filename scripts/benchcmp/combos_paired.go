package main

import "fmt"

// The async, dyn and nest combos (combos/<lang>/async/, combos/<lang>/dyn/, combos/<lang>/nest/; "paired" below): the callee is reached through a context that is not a plain call. By direction: async through an asynchronous context (Dart: await, then, listen, awaitfor; Go: go, chan, wg; Rust: thread, mpsc, scope), dyn through a call that names no function (reflect, dynamic, Any), nest through two synchronous contexts one inside the other. Both directions
// are in the one directory: the fixture <fixture> is the argument direction and <fixture>--ret the return direction, each with its own driver and its own
// line numbers, while the rows of the two are in the one truth file <fixture>.{flow,calls}.jsonl (a return row has "dir":"ret" and a cell
// <lang>-<fixture>@<ctx>:ret). A row is therefore analysed in the unit of its direction (pairedUnit), and counted under the context "<ctx>:ret" when it is a
// return row, so that the two directions are guarded apart.
const (
	dirAsync = "async"
	// dirDyn (rivus-bench v0.31.0, v0.32.0) has the layout of the async combos: both directions in one directory, the return fixtures as <fixture>--ret.
	// Its contexts are the calls that name no function (Go: reflect-call, reflect-method, reflect-index; Dart: dynamic-call, dynamic-fn, fn-apply; Rust: any-downcast, any-method).
	dirDyn = "dyn"
	// dirNest (rivus-bench v0.33.0 Go, v0.34.0 Dart and Rust) has the same layout: the callee is reached through two contexts, one inside the other (combos/<lang>/nest/). Its contexts are
	// "<outer>+<inner>" (call+generic, iface+field, closure+closure, ...: 23 pairs of the contexts that are synchronous; Dart has no ref pair, so 19), and a return row's context is "<outer>+<inner>:ret". The
	// "+" is part of the name: a context is never split, and it is counted as one.
	dirNest = "nest"
	// dirTry (rivus-bench v0.51.0, TRY-a) is the callee reached through a try (try-rethrow, try-swallow, try-return, try-finally; Go's are a closure run under defer/recover). It has the plain layout (combos/<lang>/try/fixtures/<fixture>, one direction, no --ret fixtures), so it is not a paired direction.
	dirTry = "try"

	// pairedRetSuffix is what the directory of the return fixture has after the name of the fixture, and what a context of the return direction has after
	// the context.
	pairedRetSuffix = "--ret"
	pairedRetCtx    = ":ret"
)

// hasPairedDirs tells whether the direction dir keeps both of its directions (arg and ret) in one directory (dirAsync, dirDyn, dirNest), the return fixtures being <fixture>--ret.
func hasPairedDirs(dir string) bool {
	return dir == dirAsync || dir == dirDyn || dir == dirNest
}

// pairedUnit is the name of the directory that a row of the direction ret (the "dir" of its tag) is analysed in.
func pairedUnit(fixture, ret string) string {
	if ret == dirRet {
		return fixture + pairedRetSuffix
	}
	return fixture
}

// pairedCtx is the context that a row is counted under.
func pairedCtx(ctx, ret string) string {
	if ret == dirRet {
		return ctx + pairedRetCtx
	}
	return ctx
}

// pairedLang gives the Lang that runs rivus on the fixtures of the direction dir (dirAsync, dirDyn or dirNest) of the language l. Dart (rivus-bench v0.19.0), Go (v0.20.0: go, chan, wg) and Rust (v0.21.0: thread, mpsc, scope) have them; a language that gets them
// later is one more case here, and its Lang takes the unit (a fixture or <fixture>--ret) as the fixture of every other combo.
func pairedLang(l Lang, bench, tmp, dir string) (Lang, error) {
	switch l.Name {
	case "go":
		return goComboLang(dir), nil
	case "rust":
		ws, err := rustComboWorkspace(bench, tmp, dir)
		if err != nil {
			return Lang{}, err
		}
		return rustComboLang(ws), nil
	case "dart":
		ws, err := dartComboWorkspace(bench, tmp, dir)
		if err != nil {
			return Lang{}, err
		}
		return dartComboLang(ws), nil
	}
	return Lang{}, fmt.Errorf("combos/%s/%s has a ground truth, and benchcmp does not know how to run its fixtures yet", l.Name, dir)
}

// pairedPart is one analysis of a fixture of the paired combos (async, dyn, nest): the rows of one direction (its unit is named by pairedUnit).
type pairedPart struct {
	unit    string
	keep    []Truth
	keepTag []comboTag
	calls   []CallTruth
	callTag []comboTag
}

// splitPaired divides the rows of a fixture by direction, giving each part's rows the context of their direction.
func splitPaired(fixture string, keep []Truth, keepTags []comboTag, ctruths []CallTruth, ctags []comboTag) []pairedPart {
	parts := map[string]*pairedPart{}
	var order []string
	get := func(ret string) *pairedPart {
		u := pairedUnit(fixture, ret)
		p, ok := parts[u]
		if !ok {
			p = &pairedPart{unit: u}
			parts[u] = p
			order = append(order, u)
		}
		return p
	}
	for i, t := range keep {
		tag := keepTags[i]
		p := get(tag.Dir)
		tag.Ctx = pairedCtx(tag.Ctx, tag.Dir)
		p.keep, p.keepTag = append(p.keep, t), append(p.keepTag, tag)
	}
	for i, t := range ctruths {
		tag := ctags[i]
		p := get(tag.Dir)
		tag.Ctx = pairedCtx(tag.Ctx, tag.Dir)
		p.calls, p.callTag = append(p.calls, t), append(p.callTag, tag)
	}
	out := make([]pairedPart, 0, len(order))
	for _, u := range order {
		out = append(out, *parts[u])
	}
	return out
}
