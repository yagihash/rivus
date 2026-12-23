package main

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunShapesKeepsTheOrderAndTheLimit(t *testing.T) {
	shapes := []Shape{{Name: "a", Base: 1, Steps: 3}, {Name: "b", Base: 10, Steps: 2}}
	var now, most atomic.Int32
	runs, err := runShapes(context.Background(), shapes, 2, func(_ context.Context, s *Shape, n int) (Run, error) {
		for c := now.Add(1); ; {
			m := most.Load()
			if c <= m || most.CompareAndSwap(m, c) {
				break
			}
		}
		defer now.Add(-1)
		// the smaller sizes end last, so that the order of the ends is not the order of the sizes
		time.Sleep(time.Duration(50/n) * time.Millisecond)
		return Run{N: n}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for i, s := range shapes {
		for k, n := range s.sizes() {
			if runs[i][k].N != n {
				t.Errorf("%s run %d: N=%d, want %d", s.Name, k, runs[i][k].N, n)
			}
		}
	}
	if m := most.Load(); m > 2 {
		t.Errorf("%d runs at a time, want at most 2", m)
	}
}

func TestRunShapesFailsOnTheFirstFailure(t *testing.T) {
	shapes := []Shape{{Name: "a", Base: 1, Steps: 4}}
	_, err := runShapes(context.Background(), shapes, 1, func(_ context.Context, _ *Shape, n int) (Run, error) {
		if n > 1 {
			return Run{}, errors.New("boom")
		}
		return Run{N: n}, nil
	})
	if err == nil || !strings.Contains(err.Error(), "a N=2: boom") {
		t.Fatalf("err = %v", err)
	}
}
