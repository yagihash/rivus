package main

import "github.com/yagihash/rivus/internal/model"

// The conditions of a sink are those of each of its uses: the type of an argument is what only_when says, and a constant
// argument, an entry of a map and a header set before are what not_when says.

// conditionKeys are the keys of a current sink that useConditions writes.
var conditionKeys = []string{"when_arg_type", "unless_arg_value", "unless_arg_entry", "unless_header_set"}

// useConditions are the keys only_when and not_when of a use of the sink, or the key that no condition can say.
func (c *converter) useConditions(s model.Sink) (keys map[string]any, unknown string) {
	keys = map[string]any{}
	onReceiver := false
	if w := s.WhenArgType; w != nil {
		arg := &w.Arg
		if w.Recv {
			arg, onReceiver = nil, true
		}
		keys["only_when"] = []any{condition("argument_type_is", "of", basePosition(arg, ""), *w)}
	}
	var not []any
	if u := s.UnlessArgValue; u != nil {
		not = append(not, condition("argument_constant_is", "of", basePosition(&u.Arg, ""), *u))
	}
	if u := s.UnlessArgEntry; u != nil {
		not = append(not, condition("argument_map_entry_is", "of", basePosition(u.Arg, u.Named), *u))
	}
	if u := s.UnlessHeaderSet; u != nil {
		onReceiver = onReceiver || u.Recv
		not = append(not, condition("earlier_header_is", "on", basePosition(u.Arg, ""), *u))
	}
	if not != nil {
		keys["not_when"] = not
	}
	// recv of a model file of Rust is another name of arg0
	if c.lang == "rust" && onReceiver {
		return nil, "recv"
	}
	return keys, ""
}

// condition is a condition of a model file: the fact, the position that it is of (or on), and every other key that the
// current condition sets, under the same name. A key that the fact does not have is refused when the file is read.
func condition(fact, positionKey, position string, current any) map[string]any {
	out := map[string]any{"fact": fact, positionKey: position}
	for _, key := range setKeys(current, "arg", "recv", "named") {
		out[key] = fieldOf(current, key)
	}
	return out
}
