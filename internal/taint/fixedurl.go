package taint

import (
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sites"
)

// urlParts are the fields of a net/url.URL that can hold what follows a constant `scheme://host/`: the constant holds the
// scheme, the user and the host, and there is no Opaque after "//".
var urlParts = []string{"Path", "RawPath", "RawQuery", "Fragment", "RawFragment"}

// fixedURLDests are the destinations of a move of a shipped row, from the string of a call that makes a URL with a fixed
// host (sites.FixedURL): the URL is written to urlParts and not whole, and a Host beside it is not written. The note of
// a destination that is replaced is dropped with it.
func (s *state) fixedURLDests(cc *callCtx, from, to model.Selector, dsts []Loc, note *Uncertainty) ([]Loc, *Uncertainty) {
	if cc.in.IR == nil || len(cc.roots) == 0 {
		return dsts, note
	}
	f, ok := s.eng.sites.FixedURLs[sites.IRInstr{Func: s.fn.IR.ID, Block: cc.in.IRBlock, Instr: cc.in.IRIndex}]
	if !ok || f.Symbol != cc.sym || from.Kind != model.SelArg || from.Index != f.Arg || from.Field != "" {
		return dsts, note
	}
	first := cc.roots[0]
	var out []Loc
	switch {
	case to.Field == f.Field && (to.All || to.Index == 0):
		prefix := ""
		if f.Field != "" {
			prefix = "/" + f.Field + "/*" // the field holds a pointer
		}
		for _, part := range urlParts {
			out = append(out, Loc{first, prefix + "/" + part})
		}
		for _, d := range dsts {
			if d.Root != first {
				out = append(out, d) // the error
			}
		}
		return out, nil
	case f.Field != "" && to.Field == "Host" && to.Index == 0:
		return nil, nil
	}
	return dsts, note
}
