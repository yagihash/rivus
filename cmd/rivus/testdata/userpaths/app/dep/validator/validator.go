package validator

type Validate struct{}

func New() *Validate { return &Validate{} }

func (v *Validate) Var(field any, tag string) error { return nil }
