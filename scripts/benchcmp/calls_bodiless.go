package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// bodilessCtor is an element of truth/dart/_bodiless_ctors.json of rivus-bench (v0.3.0, DESIGN.md §3): a constructor that a Dart fixture declares (or has
// by default) with no body, so that it has no probe and no call to it is a line of the calls truth. Line and Col are where a callee id would put it (the
// class name; the name after the dot of a named one); Name is `T`, `T.named` or `T.new`; Kind is implicit-default, bodiless, initializer-list, ...
type bodilessCtor struct {
	Fixture string `json:"fixture"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Type    string `json:"type"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
}

var (
	bodilessMu    sync.Mutex
	bodilessCache = map[string]map[string][]bodilessCtor{} // bench -> fixture -> constructors
)

// readBodilessCtors reads the list of the checkout bench, once for all the fixtures. A list that is missing or cannot be read is an error: the
// constructors that it names would be counted as extra edges of rivus, so the run does not go on without it.
func readBodilessCtors(bench string) (map[string][]bodilessCtor, error) {
	bodilessMu.Lock()
	defer bodilessMu.Unlock()
	if m, ok := bodilessCache[bench]; ok {
		return m, nil
	}
	file := filepath.Join(bench, "truth", "dart", "_bodiless_ctors.json")
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("%w (rivus-bench v0.3.0 or newer has it)", err)
	}
	var list []bodilessCtor
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	m := map[string][]bodilessCtor{}
	for _, c := range list {
		if c.Fixture == "" || c.Name == "" || c.Line <= 0 {
			return nil, fmt.Errorf("%s: an element has no fixture, name or line: %+v", file, c)
		}
		m[c.Fixture] = append(m[c.Fixture], c)
	}
	bodilessCache[bench] = m
	return m, nil
}

// ctorName is the name of a constructor as the list writes it, from the id that rivus gives ("file:///x/fixture.dart#Box.new", "...#Box.named"): the
// part after the "#", and the unnamed one without ".new" (the list writes `T` or `T.new`: both are `T`).
func ctorName(id string) string {
	if i := strings.LastIndex(id, "#"); i >= 0 {
		id = id[i+1:]
	}
	return strings.TrimSuffix(id, ".new")
}

// dartBodiless gives the function that says whether the callee with the id, declared at a place, is a constructor of the list for the fixture: the same
// name, and the same line as the list (rivus may put a column of its own: the start of the declaration) or, only for an element of kind implicit-default,
// no place of its own (the constructor that the compiler makes for a class that has none: 1:1). Another kind is declared in the source and has a line.
func dartBodiless(bench, fixture string) (func(Pos, string) bool, error) {
	all, err := readBodilessCtors(bench)
	if err != nil {
		return nil, err
	}
	list := all[fixture]
	return func(callee Pos, id string) bool {
		name := ctorName(id)
		for _, c := range list {
			if ctorName(c.Name) == name && (callee.Line == c.Line || (c.Kind == "implicit-default" && callee.Line == 1 && callee.Col == 1)) {
				return true
			}
		}
		return false
	}, nil
}
