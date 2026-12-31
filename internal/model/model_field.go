package model

import (
	"fmt"
	"strings"
)

// A destination can name a field of the result: `result.0` is the first field of a tuple that the call returns, `result.Some.0.1`
// the second field of the tuple inside the `Some` of an Option (`Ok.0` and `Err.0` the same for a Result). The fields are the
// ones the Rust extractor names (a tuple's `0`, `1`, ..., an enum variant's field `Variant.N`), so a flow can write the key
// and the value of an `Option<(&K, &V)>` (BTreeMap::first_key_value) apart. The Option or the Result is not looked through:
// a model says it, so `result.0` of an Option is a field that the value does not have. Only a destination takes one, and only
// of a single result (`result`, `resultN`).
//
// A field can also be named by its name (parseNamedField). The source of a flow names one of the receiver or of an argument
// (`recv.URL`, `arg0.a.b`): only what the field holds moves. A destination names one of them or of a single result
// (`result0.URL`): the value moves into the field alone. The other places that name a position (`calls:`) refuse a field.
//
// Selector.Field is the steps joined with "/" and without a leading one ("Some.0/1"), the way a path of a location goes below its
// root.

// variantFields are the variants whose field is written as `Variant.N` (an Option's or a Result's content).
var variantFields = map[string]bool{"Some": true, "Ok": true, "Err": true}

// parseResultField parses `result.0`, `result1.Some.0.0` and the like. ok is false where s is no field of a result.
func parseResultField(s string) (sel Selector, ok bool, err error) {
	if !strings.HasPrefix(s, "result") {
		return Selector{}, false, nil
	}
	i := strings.IndexByte(s, '.')
	if i < 0 {
		return Selector{}, false, nil
	}
	base, perr := ParseSelector(s[:i])
	if perr != nil || base.Kind != SelResult || base.All {
		return Selector{}, false, nil
	}
	toks := strings.Split(s[i+1:], ".")
	var steps []string
	for k := 0; k < len(toks); k++ {
		t := toks[k]
		switch {
		case isFieldNumber(t):
			steps = append(steps, t)
		case variantFields[t] && k+1 < len(toks) && isFieldNumber(toks[k+1]):
			steps = append(steps, t+"."+toks[k+1])
			k++
		default:
			if t == "content" && len(toks) == 1 {
				return Selector{}, false, nil // `result.content`: the error of a content of a result, from ParseDest
			}
			return Selector{}, true, fmt.Errorf("invalid destination %q (a field of a result is a number or Some.N, Ok.N, Err.N, as result.Some.0.1)", s)
		}
	}
	base.Field = strings.Join(steps, "/")
	return base, true, nil
}

func isFieldNumber(t string) bool {
	return t != "" && (t == "0" || (t[0] != '0' && strings.Trim(t, "0123456789") == ""))
}

// parseNamedField parses `recv.F`, `argN.F.G`, and with results `resultN.F`: the fields that the source of a flow reads or
// that its destination writes. A name of a part (`.value`, `.wrapped`) or `.content` is a field only when it is quoted
// (`arg0."value"`). A name is an identifier, so that a numbered field (parseResultField) is none. ok is false for every
// other text.
func parseNamedField(s string, results bool) (Selector, bool) {
	steps := strings.Split(s, ".")
	base, err := ParseSelector(steps[0])
	if err != nil || len(steps) < 2 || base.All ||
		(base.Kind != SelArg && base.Kind != SelRecv && (!results || base.Kind != SelResult)) {
		return Selector{}, false
	}
	for i, st := range steps[1:] {
		name, ok := fieldStep(st)
		if !ok {
			return Selector{}, false
		}
		steps[i+1] = name
	}
	base.Field = strings.Join(steps[1:], "/")
	return base, true
}

// fieldStep reads one step of a path that selects a field by its name: a name of a part (`value`, `wrapped`) or `content`
// is one only when it is quoted.
func fieldStep(st string) (name string, ok bool) {
	if quoted, is := strings.CutPrefix(st, `"`); is {
		if st, is = strings.CutSuffix(quoted, `"`); !is {
			return "", false
		}
	} else if st == "content" || st == "value" || st == "wrapped" {
		return "", false
	}
	return st, isFieldName(st)
}

func isFieldName(s string) bool {
	for i, r := range s {
		if !IdentifierRune(r, i == 0) {
			return false
		}
	}
	return s != ""
}

// FieldPath are the names of Selector.Field where it names fields by name, and nil where it is empty or a numbered field of a
// result (`result.0`, `result.Some.0.1`), which the program need not use anywhere.
func (s Selector) FieldPath() []string {
	if s.Field == "" {
		return nil
	}
	names := strings.Split(s.Field, "/")
	for _, n := range names {
		if !isFieldName(n) {
			return nil
		}
	}
	return names
}
