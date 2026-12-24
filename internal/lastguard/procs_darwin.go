package lastguard

import "golang.org/x/sys/unix"

// processParents is the parent of each process of the system.
func processParents() map[int]int {
	out := map[int]int{}
	procs, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return out
	}
	for _, p := range procs {
		out[int(p.Proc.P_pid)] = int(p.Eproc.Ppid)
	}
	return out
}
