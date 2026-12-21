// Package capmadeat: one method value made in two places (First and Second) and applied by one call (the f(r) of apply).
// The call's edge to the wrapper (HandleA$bound) is joined to both make sites, and `graph calls` lists them in the order
// of file, line and column.
package capmadeat

import "os"

type Req struct{ Path string }

type Server struct{}

func save(p string) { os.Create(p) }

func (s *Server) HandleA(r *Req) { save(r.Path) }

func apply(f func(*Req), r *Req) { f(r) }

func First(s *Server) {
	apply(s.HandleA, &Req{Path: "x"})
}

func Second(s *Server) {
	apply(s.HandleA, &Req{Path: "y"})
}
