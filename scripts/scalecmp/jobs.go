package main

import (
	"context"
	"fmt"
	"sync"
)

// runShapes measures every size of every shape, at most jobs at a time (less than 1 is 1), and gives the runs of each shape
// in the order of its sizes, whatever order they ended in. The first failure stops the runs under way and is the error.
func runShapes(ctx context.Context, shapes []Shape, jobs int, measureOne func(context.Context, *Shape, int) (Run, error)) ([][]Run, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		wg    sync.WaitGroup
		once  sync.Once
		first error
	)
	slots := make(chan struct{}, max(jobs, 1))
	runs := make([][]Run, len(shapes))
	for i := range shapes {
		s := &shapes[i]
		sizes := s.sizes()
		runs[i] = make([]Run, len(sizes))
		for k, n := range sizes {
			slots <- struct{}{}
			if ctx.Err() != nil {
				<-slots
				break
			}
			wg.Add(1)
			go func() {
				defer func() { <-slots; wg.Done() }()
				r, err := measureOne(ctx, s, n)
				if err != nil {
					once.Do(func() {
						first = fmt.Errorf("%s N=%d: %w", s.Name, n, err)
						cancel()
					})
					return
				}
				runs[i][k] = r
			}()
		}
	}
	wg.Wait()
	if first != nil {
		return nil, first
	}
	// a cancel from outside: what was not started has no run
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return runs, nil
}
