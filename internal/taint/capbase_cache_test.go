package taint

import (
	"sync"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The kept step of a closure is the one that is made from its name, whether the program knows the function (a Dart
// function of the project is named by its file in the project, not by the URI of its ID) or not, the first time and
// every time after, also when the workers ask at once.
func TestCapBaseOfOrigin(t *testing.T) {
	inProject := &sg.Func{ID: "file:///home/a/proj/bin/a.dart#f$1", Pos: ir.Pos{File: "bin/a.dart"}}
	eng := &Engine{prog: &sg.Program{ByID: map[string]*sg.Func{inProject.ID: inProject}}}
	want := map[string]string{
		inProject.ID: capBase("file:bin/a.dart#f$1"),
		"pkg.f$1":    capBase("pkg.f$1"),
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s := &state{eng: eng}
			for range 2 {
				for id, w := range want {
					if got := s.capBaseOfOrigin(id); got != w {
						t.Errorf("capBaseOfOrigin(%q) = %q, want %q", id, got, w)
					}
				}
			}
		}()
	}
	wg.Wait()
}

// A step that is already made costs no allocation: capCutMirror asks for it for each function value of each cell.
func TestCapBaseOfOriginKeeps(t *testing.T) {
	s := &state{eng: &Engine{prog: &sg.Program{}}}
	id := "package:app/a_long_library_name_of_the_project.dart#Context.method$12"
	s.capBaseOfOrigin(id)
	if n := testing.AllocsPerRun(100, func() { s.capBaseOfOrigin(id) }); n != 0 {
		t.Errorf("allocations per call = %v, want 0", n)
	}
}
