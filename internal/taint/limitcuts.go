package taint

import (
	"sort"

	"github.com/yagihash/rivus/internal/sg"
)

// Limits of the pointers leave flows out where they are reached: the aliases a summary says (maxAliasOuts, aliasDepth), the
// cells that one write through pointers is followed to (mirror) and the pointers followed below a cut path (maxPtrCutHops).
// The functions where they were reached are noted as they are analysed, and each limit has one record.

func (e *Engine) noteAliasCut(fn *sg.Func) {
	e.mu.Lock()
	e.aliasCut[fn] = true
	e.mu.Unlock()
}

func (e *Engine) noteAliasDeep(fn *sg.Func) {
	e.mu.Lock()
	e.aliasDeep[fn] = true
	e.mu.Unlock()
}

func (e *Engine) noteMirrorCut(fn *sg.Func) {
	e.mu.Lock()
	e.mirrorCut[fn] = true
	e.mu.Unlock()
}

func (e *Engine) notePtrCut(fn *sg.Func) {
	e.mu.Lock()
	e.ptrCut[fn] = true
	e.mu.Unlock()
}

// cutRecords are the alias_limit, mirror_limit and ptr_cut_limit records of depth_limit, each with the functions in Candidates.
func (e *Engine) cutRecords() []*Uncertainty {
	var out []*Uncertainty
	add := func(fns map[*sg.Func]bool, before, after string) {
		if len(fns) == 0 {
			return
		}
		var ids []string
		for fn := range fns {
			ids = append(ids, e.funcID(fn))
		}
		sort.Strings(ids)
		u := newUncertainty(KindDepthLimit, before+itoa(len(ids))+after, "")
		u.Candidates = ids
		out = append(out, u)
	}
	add(e.aliasCut, "alias_limit: in ", " functions the summary had more than "+itoa(maxAliasOuts)+
		" places that hold a pointer to a parameter or a package variable (or, in Go, more ways than that to one object that may hold one), and the rest were left out: a write through one of those after a call of the function does not reach what it points to (flows can be missing)")
	add(e.aliasDeep, "alias_limit: in ", " functions the summary had places more than "+itoa(aliasDepth(e.opts.K))+
		" steps deep that hold a pointer to a parameter or a package variable, and they were left out: a write through one of those after a call of the function does not reach what it points to (flows can be missing)")
	add(e.mirrorCut, "mirror_limit: in ", " functions a write through pointers was followed to 64 places and no further: what else it writes to is not all known (flows can be missing)")
	add(e.ptrCut, "ptr_cut_limit: in ", " functions a write below a cut path was followed through "+itoa(maxPtrCutHops)+
		" pointers and no further: it does not reach what the objects beyond hold (flows can be missing)")
	return out
}
