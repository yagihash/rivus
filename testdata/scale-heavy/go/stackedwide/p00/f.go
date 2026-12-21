package p00

import (
	"scale/model"
)

func F0(r *model.Rec, s string) string {
	v := s
	v += r.F1
	return v
}
