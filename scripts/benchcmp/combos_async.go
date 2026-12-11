package main

import "fmt"

// The async combos (combos/<lang>/async/): the callee is reached through an asynchronous context (Dart: await, then, listen, awaitfor; Go: go, chan, wg; Rust: thread, mpsc, scope). Both directions
// are in the one directory: the fixture <fixture> is the argument direction and <fixture>--ret the return direction, each with its own driver and its own
// line numbers, while the rows of the two are in the one truth file <fixture>.{flow,calls}.jsonl (a return row has "dir":"ret" and a cell
// <lang>-<fixture>@<ctx>:ret). A row is therefore analysed in the unit of its direction (asyncUnit), and counted under the context "<ctx>:ret" when it is a
// return row, so that the two directions are guarded apart.
const (
	dirAsync = "async"
	// dirDyn (rivus-bench v0.31.0, v0.32.0) has the layout of the async combos: both directions in one directory, the return fixtures as <fixture>--ret.
	// Its contexts are the calls that name no function (Go: reflect-call, reflect-method, reflect-index; Dart: dynamic-call, dynamic-fn, fn-apply; Rust: any-downcast, any-method).
	dirDyn = "dyn"

	// asyncRetSuffix is what the directory of the return fixture has after the name of the fixture, and what a context of the return direction has after
	// the context.
	asyncRetSuffix = "--ret"
	asyncRetCtx    = ":ret"
)

// asyncUnit is the name of the directory that a row of the direction ret (the "dir" of its tag) is analysed in.
func asyncUnit(fixture, ret string) string {
	if ret == dirRet {
		return fixture + asyncRetSuffix
	}
	return fixture
}

// asyncCtx is the context that a row is counted under.
func asyncCtx(ctx, ret string) string {
	if ret == dirRet {
		return ctx + asyncRetCtx
	}
	return ctx
}

// asyncLang gives the Lang that runs rivus on the fixtures of the direction dir (dirAsync or dirDyn) of the language l. Dart (rivus-bench v0.19.0), Go (v0.20.0: go, chan, wg) and Rust (v0.21.0: thread, mpsc, scope) have them; a language that gets them
// later is one more case here, and its Lang takes the unit (a fixture or <fixture>--ret) as the fixture of every other combo.
func asyncLang(l Lang, bench, tmp, dir string) (Lang, error) {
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

// asyncPart is one analysis of a fixture of the async combos: the rows of one direction (its unit is named by asyncUnit).
type asyncPart struct {
	unit    string
	keep    []Truth
	keepTag []comboTag
	calls   []CallTruth
	callTag []comboTag
}

// splitAsync divides the rows of a fixture by direction, giving each part's rows the context of their direction.
func splitAsync(fixture string, keep []Truth, keepTags []comboTag, ctruths []CallTruth, ctags []comboTag) []asyncPart {
	parts := map[string]*asyncPart{}
	var order []string
	get := func(ret string) *asyncPart {
		u := asyncUnit(fixture, ret)
		p, ok := parts[u]
		if !ok {
			p = &asyncPart{unit: u}
			parts[u] = p
			order = append(order, u)
		}
		return p
	}
	for i, t := range keep {
		tag := keepTags[i]
		p := get(tag.Dir)
		tag.Ctx = asyncCtx(tag.Ctx, tag.Dir)
		p.keep, p.keepTag = append(p.keep, t), append(p.keepTag, tag)
	}
	for i, t := range ctruths {
		tag := ctags[i]
		p := get(tag.Dir)
		tag.Ctx = asyncCtx(tag.Ctx, tag.Dir)
		p.calls, p.callTag = append(p.calls, t), append(p.callTag, tag)
	}
	out := make([]asyncPart, 0, len(order))
	for _, u := range order {
		out = append(out, *parts[u])
	}
	return out
}
