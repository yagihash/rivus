package taint

import "testing"

func TestElemSeenMapIsReusedAndEmptied(t *testing.T) {
	s := &state{}
	a := s.newElemSeen(100)
	for i := 0; i < 100; i++ {
		a.add(Elem{Param: int32(i)}, i)
	}
	s.releaseElemSeen(a)
	b := s.newElemSeen(100)
	if got := b.at(Elem{Param: 3}); got != -1 {
		t.Fatalf("a reused set kept an element: at = %d", got)
	}
	b.add(Elem{Param: 3}, 7)
	if got := b.at(Elem{Param: 3}); got != 7 {
		t.Fatalf("at = %d, want 7", got)
	}
}

func TestElemSeenLargeMapIsLetGo(t *testing.T) {
	s := &state{}
	a := s.newElemSeen(100)
	for i := 0; i <= elemSeenKeep; i++ {
		a.add(Elem{Param: int32(i)}, i)
	}
	s.releaseElemSeen(a)
	if s.seenMap != nil {
		t.Fatal("a map that grew past the limit was kept")
	}
}
