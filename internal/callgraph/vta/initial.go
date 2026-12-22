// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package vta

import (
	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/ssa"

	"github.com/yagihash/rivus/internal/callgraph/vta/internal/chautil"
)

// calleesFunc abstracts call graph in one direction,
// from call sites to callees.
type calleesFunc func(ssa.CallInstruction) []*ssa.Function

// makeCalleesFunc returns an initial call graph for vta as a
// calleesFunc. If c is not nil, returns callees as given by c.
// Otherwise, it returns chautil.LazyCallees over fs.
func makeCalleesFunc(fs map[*ssa.Function]bool, c *callgraph.Graph) calleesFunc {
	if c == nil {
		return chautil.LazyCallees(fs)
	}
	// The callees of each call of a caller, indexed when the first of them is
	// asked for: looking through the edges of the caller at each call takes the
	// square of the number of calls.
	callers := make(map[*ssa.Function]map[ssa.CallInstruction][]*ssa.Function)
	return func(call ssa.CallInstruction) []*ssa.Function {
		sites, ok := callers[call.Parent()]
		if !ok {
			sites = make(map[ssa.CallInstruction][]*ssa.Function)
			if node := c.Nodes[call.Parent()]; node != nil {
				for _, edge := range node.Out {
					sites[edge.Site] = append(sites[edge.Site], edge.Callee.Func)
				}
			}
			callers[call.Parent()] = sites
		}
		return sites[call]
	}
}
