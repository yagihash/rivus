package taint

import "sort"

// PassSize is how big the summaries were at the end of one pass, by the kind of output their elements are in, and how much
// was carried from callees into callers during the pass. A run that does not converge is narrowed with it: it says which
// kind of output grows (a package variable, a parameter, a result, a throw) and whether the growth is in the summaries or
// in the work of applying them. A diagnostic of -pass-stats: it changes nothing in what is found.
type PassSize struct {
	Pass   int `json:"pass"`
	Global int `json:"global"`
	Param  int `json:"param"`
	Result int `json:"result"`
	Throw  int `json:"throw"`
	// ParamWhole is the number of elements of Param, Result and Throw outputs that are a parameter's own taint at no path
	// (the whole of a parameter): the part of the growth that a path depth limit does not bound.
	ParamWhole int `json:"param_whole"`
	// FuncValues is the number of elements, of any output, that are a function value (isFuncElem).
	FuncValues int `json:"func_values"`
	// Largest are the functions with the most elements at the end of the pass (at most passSizeTop), by output kind.
	Largest []PassFunc `json:"largest,omitempty"`
	// Expansions is how many symbolic elements of a callee's summary were applied at a call during the pass, and Mapped how
	// many elements they came to in the caller (before the callers put them into their cells).
	Expansions int64 `json:"expansions"`
	Mapped     int64 `json:"mapped_elems"`
}

// PassFunc is the size of one function's summary, by the kind of output.
type PassFunc struct {
	Func   string `json:"func"`
	Global int    `json:"global,omitempty"`
	Param  int    `json:"param,omitempty"`
	Result int    `json:"result,omitempty"`
	Throw  int    `json:"throw,omitempty"`
}

func (f PassFunc) total() int { return f.Global + f.Param + f.Result + f.Throw }

const passSizeTop = 5

// notePassSize records the summaries as they stand at the end of a pass. Only with -pass-stats.
func (e *Engine) notePassSize(pass int) {
	if !e.opts.PassStats {
		return
	}
	ps := PassSize{Pass: pass, Expansions: e.expansions.Swap(0), Mapped: e.mappedElems.Swap(0)}
	var all []PassFunc
	for _, sum := range e.summaries {
		f := PassFunc{Func: sum.Func}
		for _, o := range sum.Outputs {
			n := len(o.Elems)
			switch o.Kind {
			case OutGlobal:
				ps.Global, f.Global = ps.Global+n, f.Global+n
			case OutParam:
				ps.Param, f.Param = ps.Param+n, f.Param+n
			case OutResult:
				ps.Result, f.Result = ps.Result+n, f.Result+n
			case OutThrow:
				ps.Throw, f.Throw = ps.Throw+n, f.Throw+n
			}
			for _, oe := range o.Elems {
				if oe.E.Kind == Param && oe.E.path == 0 {
					ps.ParamWhole++
				}
				if isFuncElem(oe.E) {
					ps.FuncValues++
				}
			}
		}
		if f.total() > 0 {
			all = append(all, f)
		}
	}
	// the largest first; equal sizes by name, so that the list is the same every time
	sort.Slice(all, func(i, j int) bool {
		if a, b := all[i].total(), all[j].total(); a != b {
			return a > b
		}
		return all[i].Func < all[j].Func
	})
	ps.Largest = all[:min(len(all), passSizeTop)]
	e.passSizes = append(e.passSizes, ps)
}
