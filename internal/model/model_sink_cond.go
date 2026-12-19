package model

import (
	"fmt"
	"strings"
)

// ArgValueCond is a condition on an argument that is a constant string: the sink does not apply when the argument
// is a constant that is one of Values (`unless_arg_value`). It is for an API that is given the Content-Type of the
// response as an argument. An argument that is not a constant never satisfies it, so the sink stays.
type ArgValueCond struct {
	Arg       int      `yaml:"arg"`
	MediaType bool     `yaml:"media_type"`
	Values    []string `yaml:"values"`
}

// ValueMatches reports whether a constant is one of Values (as ArgEntryCond.ValueMatches).
func (c *ArgValueCond) ValueMatches(v string) bool {
	return (&ArgEntryCond{MediaType: c.MediaType, Values: c.Values}).ValueMatches(v)
}

// HeaderSetCond is a condition on the headers of a response that a function sets before it writes the body:
// the sink does not apply to a call on the object when, in the same function, a call of Set with a constant key
// (Key) and a constant value (one of Values) is made on the header map that Via gives for that object, the call
// runs on every path before the sink, and between them (and before it) nothing else touches the object or its
// header map, except the calls of the other sinks that carry this same condition (they only write).
//
// The object is the receiver (Recv: true) or the argument at Arg. Via is the symbol of the method that is called
// on the object and returns the header map (`(net/http.ResponseWriter).Header`); Set is the symbol of the method
// that is called on that map with the key at position 0 and the value at position 1 (`(net/http.Header).Set`).
// A header that is set in another function, under a condition, from a value that is not a constant, or after
// something else that may write the headers (a call that is given the object) is not read: the sink stays.
//
// Seal (optional) is the method that sends the headers as they are now and fixes them (`WriteHeader`). A call of it
// after the Set changes nothing in the headers: the Set is already in what was sent, and a later change of the header
// map no longer reaches the response (a 1xx status does not fix them, but a later Set is read as a touch of its own, so
// that case stays right), so it does not stand in the way, as long as the Set runs before it on every
// path to the sink (the Set dominates the sink and no Seal is before the Set). A call of it before the Set, or on a path
// that the Set does not come before, makes the Set useless: it stands in the way like any other call.
type HeaderSetCond struct {
	Recv       bool     `yaml:"recv"`
	Arg        *int     `yaml:"arg"`
	Via        string   `yaml:"via"`
	Set        string   `yaml:"set"`
	Seal       string   `yaml:"seal"`
	Key        string   `yaml:"key"`
	IgnoreCase bool     `yaml:"ignore_case"`
	MediaType  bool     `yaml:"media_type"`
	Values     []string `yaml:"values"`
}

// Entry is the part of the condition that reads the key and the value, as ArgEntryCond does.
func (c *HeaderSetCond) Entry() *ArgEntryCond {
	return &ArgEntryCond{Key: c.Key, IgnoreCase: c.IgnoreCase, MediaType: c.MediaType, Values: c.Values}
}

func checkValueList(values []string, mediaType bool, what string) error {
	if len(values) == 0 {
		return fmt.Errorf("%s needs values: without them the condition never holds", what)
	}
	for _, v := range values {
		if v == "" || v == "*" {
			return fmt.Errorf("%s: values: %q matches nothing useful (a suffix is *text)", what, v)
		}
		if mediaType && v != strings.ToLower(v) {
			return fmt.Errorf("%s: values: %q is compared in lower case (media_type), write it so", what, v)
		}
	}
	return nil
}
