package ir

import "slices"

// InstancesWithCanonical are Instances and, for each that CanonType spells another way, that spelling too: what a row
// that names a generic without type arguments is made for.
func (p *Program) InstancesWithCanonical() []string {
	canon := p.CanonType()
	instances := slices.Clone(p.Instances)
	for _, n := range p.Instances {
		if c := canon.Canon(n); c != n {
			instances = append(instances, c)
		}
	}
	return instances
}
