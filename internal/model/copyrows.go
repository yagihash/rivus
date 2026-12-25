package model

// copyRows makes, for each name that names gives for the key of a row (the field or the type of a row that is indexed by
// one), a row of that name beside it: the index is by the exact symbol, so a row that stands for several names is a row of
// each. The rows of the sets are not changed.
func (r *Rules) copyRows(names func(key string) []string) {
	for key, v := range r.CallSources {
		for _, c := range names(key) {
			for _, s := range v {
				s.Symbol = c
				r.CallSources[c] = append(r.CallSources[c], s)
			}
		}
	}
	for key, v := range r.OwnResults {
		for _, c := range names(key) {
			for _, o := range v {
				o.Symbol = c
				r.OwnResults[c] = append(r.OwnResults[c], o)
			}
		}
	}
	for key, v := range r.ParamFuncs {
		for _, c := range names(key) {
			for _, s := range v {
				s.Symbol = c
				r.ParamFuncs[c] = append(r.ParamFuncs[c], s)
			}
		}
	}
	for key, v := range r.CallbackParams {
		for _, c := range names(key) {
			for _, s := range v {
				s.Symbol = c
				r.CallbackParams[c] = append(r.CallbackParams[c], s)
			}
		}
	}
	for key, v := range r.Fields {
		for _, c := range names(key) {
			for _, s := range v {
				s.Field = c
				r.Fields[c] = append(r.Fields[c], s)
			}
		}
	}
	for _, s := range r.ParamTypes[:len(r.ParamTypes):len(r.ParamTypes)] {
		for _, c := range names(s.Type) {
			cp := s
			cp.Type = c
			r.ParamTypes = append(r.ParamTypes, cp)
		}
	}
	for key, v := range r.Sinks {
		for _, c := range names(key) {
			for _, s := range v {
				s.Symbol = c
				r.Sinks[c] = append(r.Sinks[c], s)
			}
		}
	}
	for key, v := range r.Sanitizers {
		for _, c := range names(key) {
			for _, s := range v {
				s.Symbol = c
				r.Sanitizers[c] = append(r.Sanitizers[c], s)
			}
		}
	}
	for key, v := range r.Propagators {
		for _, c := range names(key) {
			for _, s := range v {
				s.Symbol = c
				r.Propagators[c] = append(r.Propagators[c], s)
			}
		}
	}
	for key, v := range r.Roles {
		for _, c := range names(key) {
			if _, written := r.Roles[c]; !written { // a symbol has one role: the row written for the name itself stands
				v.Symbol = c
				r.Roles[c] = v
			}
		}
	}
	for _, set := range []map[string]bool{r.Calls, r.ReadImpls, r.SelfFirst, r.ConfigReads, r.RunsRecv, r.GlobalsHoldNothing} {
		for key := range set {
			for _, c := range names(key) {
				set[c] = true
			}
		}
	}
}
