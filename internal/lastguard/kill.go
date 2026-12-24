//go:build darwin || linux

package lastguard

import (
	"os"
	"syscall"
)

// killChildren kills every process that descends from this one, and the process groups that they lead (the sandbox starts
// a session of its own, and what it started may have lost its parent). They are stopped first, so that none of them starts
// another while the rest is looked for.
func killChildren() {
	var found []int
	seen := map[int]bool{}
	for range 3 {
		parents := processParents()
		tree := map[int]bool{os.Getpid(): true}
		for grew := true; grew; {
			grew = false
			for pid, ppid := range parents {
				if tree[ppid] && !tree[pid] && pid > 1 {
					tree[pid], grew = true, true
				}
			}
		}
		added := false
		for pid := range tree {
			if pid != os.Getpid() && !seen[pid] {
				seen[pid], added = true, true
				found = append(found, pid)
				_ = syscall.Kill(pid, syscall.SIGSTOP)
			}
		}
		if !added {
			break
		}
	}
	for _, pid := range found {
		_ = syscall.Kill(-pid, syscall.SIGKILL) // fails when pid leads no group
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
}
