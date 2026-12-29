package modelfile

// Language is the language that the file says it is about, where it is a model file that could be read; else "".
func (p *Parsed) Language() string {
	if p.model == nil {
		return ""
	}
	return p.model.Language
}

// RuleFunctions are the functions that the rules of the file name, where it is a rule file that could be read.
func (p *Parsed) RuleFunctions() []string {
	if p.rules == nil {
		return nil
	}
	var out []string
	add := func(pairs []Pair) {
		for _, pair := range pairs {
			for _, u := range pair.UsedAs {
				if u.Function != "" {
					out = append(out, u.Function)
				}
			}
		}
	}
	for _, e := range p.rules.Rules {
		switch r := e.(type) {
		case *Rule:
			add(r.Pairs)
		case *ExtendRule:
			add(r.Pairs)
			add(r.ToPair)
		}
	}
	return out
}
