package main

func run_int() {
	k0 := &K0{}
	k1 := &K1{}
	k2 := &K2{}
	k3 := &K3{}
	k4 := &K4{}
	k5 := &K5{}
	k6 := &K6{}
	k7 := &K7{}
	k8 := &K8{}
	k9 := &K9{own: 19}
	k10 := &K10{}
	k11 := &K11{own: 21}
	parts := []Part{
		k0,
		k1,
		k2,
		k3,
		k4,
		k5,
		k6,
		k7,
		k8,
		k9,
		k10,
		k11,
	}
	k0.link(parts)
	k1.link(parts)
	k2.link(parts)
	k3.link(parts)
	k4.link(parts)
	k5.link(parts)
	k6.link(parts)
	k7.link(parts)
	k8.link(parts)
	k9.link(parts)
	k10.link(parts)
	k11.link(parts)
	parts[0].Walk(0)
}

func run_string() {
	k0 := &s_K0{}
	k1 := &s_K1{}
	k2 := &s_K2{}
	k3 := &s_K3{}
	k4 := &s_K4{}
	k5 := &s_K5{}
	k6 := &s_K6{}
	k7 := &s_K7{}
	k8 := &s_K8{}
	k9 := &s_K9{own: "19"}
	k10 := &s_K10{}
	k11 := &s_K11{own: "21"}
	parts := []s_Part{
		k0,
		k1,
		k2,
		k3,
		k4,
		k5,
		k6,
		k7,
		k8,
		k9,
		k10,
		k11,
	}
	k0.link(parts)
	k1.link(parts)
	k2.link(parts)
	k3.link(parts)
	k4.link(parts)
	k5.link(parts)
	k6.link(parts)
	k7.link(parts)
	k8.link(parts)
	k9.link(parts)
	k10.link(parts)
	k11.link(parts)
	parts[0].Walk("")
}

var lanes = []lane{
	{"int", 8, run_int},
	{"string", 8, run_string},
}
