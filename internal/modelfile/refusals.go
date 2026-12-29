package modelfile

import (
	"fmt"

	"github.com/yagihash/rivus/internal/model"
)

// keyWords are the words of a sentence that differ between the keys of a model file and those of package model.
type keyWords struct{ fn, ret, flows string }

var (
	// fileWords are for a row as it is read, ruleWords for what only the whole rule set shows.
	fileWords = keyWords{fn: "function_at", ret: "return_to", flows: "moves"}
	ruleWords = keyWords{fn: "fn", ret: "ret", flows: "flows"}
)

func (w keyWords) key(r *model.Refusal) string {
	switch r.Key {
	case model.KeyFn:
		return w.fn
	case model.KeyRet:
		return w.ret
	case model.KeyWith:
		return fmt.Sprintf("with[%d]", r.Item)
	}
	return string(r.Key)
}

// sentence is what a refusal says, without its place: the key it is about, if any, and why.
func (w keyWords) sentence(r *model.Refusal) string {
	text := refusalTexts[r.Kind](r, w)
	if r.Key != "" {
		return w.key(r) + ": " + text
	}
	return text
}

// placed is the sentence with the place of the row before it.
func (w keyWords) placed(r *model.Refusal) string {
	sep := ": "
	if r.Key != "" {
		sep = "."
	}
	return fmt.Sprintf("%s.%s[%d]%s%s", r.Row, r.List, r.Index, sep, w.sentence(r))
}

func fixed(text string) func(*model.Refusal, keyWords) string {
	return func(*model.Refusal, keyWords) string { return text }
}

// refusalTexts has the sentence of every model.RefusalKind.
var refusalTexts = [model.NumRefusalKinds]func(r *model.Refusal, w keyWords) string{
	model.RefusedSecondAlias:           fixed("a model has at most one flow with alias (the result is the same storage as one argument)"),
	model.RefusedSource:                func(r *model.Refusal, _ keyWords) string { return r.Err.Error() },
	model.RefusedDest:                  func(r *model.Refusal, _ keyWords) string { return r.Err.Error() },
	model.RefusedAliasFromCell:         fixed("alias needs the whole argument, not a cell of it"),
	model.RefusedVarargKeys:            fixed("varargs and varargN go with a plain flow, not with keep_shape, same_shape, same_shape_if_target, alias or channel"),
	model.RefusedAliasFromReceiverPart: fixed("alias needs the whole argument, not a part of the receiver"),
	model.RefusedShapeToField:          fixed("keep_shape, alias and channel go with the whole position, not a field of it"),
	model.RefusedShapeOfPart:           fixed("a named part goes with a plain flow, not with keep_shape, same_shape, alias or channel"),
	model.RefusedSourceFieldKeys:       fixed("a field of the source goes with a plain flow, not with keep_shape, same_shape, same_shape_if_target, alias, channel, bare or through_pointer"),
	model.RefusedBareKeys:              fixed("bare goes with a plain flow, not with keep_shape, same_shape, same_shape_if_target, alias, channel or a named part of the source"),
	model.RefusedErrorOperands: func(r *model.Refusal, _ keyWords) string {
		return fmt.Sprintf("error_operands is %q or %q, not %q", model.ErrorOperandsBare, model.ErrorOperandsParts, r.Value)
	},
	model.RefusedErrorOperandsSource:      fixed("error_operands goes with a plain flow from args"),
	model.RefusedErrorOperandsWithoutPart: fixed(fmt.Sprintf("error_operands %q goes with a named part of the destination", model.ErrorOperandsParts)),
	model.RefusedSameShape:                fixed("same_shape goes with the whole result or the whole of an argument, and not with keep_shape, alias or channel"),
	model.RefusedSameShapeIfTarget:        fixed("same_shape_if_target goes with the whole of an argument, and not with same_shape, keep_shape, alias or channel"),
	model.RefusedIntoHeld:                 fixed("into_held goes with the whole of one argument (to: argN, not a cell, content, part or field of it), and not with keep_shape, same_shape, same_shape_if_target, alias or channel"),
	model.RefusedThroughPointerAlone:      fixed("through_pointer goes with keep_shape"),
	model.RefusedThroughPointerDest: func(r *model.Refusal, _ keyWords) string {
		return fmt.Sprintf("through_pointer goes with one result (to: result or resultN), not %q: what the pointer refers to is read into one result only (an argument or the receiver does not get it, and of results only the first would)", r.Value)
	},
	model.RefusedKeepShapeToCell: fixed("keep_shape goes with the whole destination, not a cell of it"),
	model.RefusedAliasDest:       fixed("alias goes with to: result"),
	model.RefusedAliasFromResult: fixed("alias needs an argument to be the same storage as"),

	model.RefusedPosition: func(r *model.Refusal, w keyWords) string {
		want, hint := "", ""
		if r.Results {
			want = ", resultN"
		}
		switch {
		case r.Value != "none":
		case r.Key == model.KeyWith:
			hint = "; to pass nothing write {param: N, from: none}"
		case r.Key == model.KeyRet:
			hint = "; leave " + w.ret + " out when the result is dropped"
		}
		return fmt.Sprintf("%q is not a position (recv or argN%s)%s", r.Value, want, hint)
	},
	model.RefusedFnAndMethod: func(_ *model.Refusal, w keyWords) string {
		return "exactly one of " + w.fn + " (the argument that is called) and method (the method of the receiver's trait that is called) is required"
	},
	model.RefusedMethodName: func(r *model.Refusal, _ keyWords) string { return fmt.Sprintf("%q is not a method name", r.Value) },
	model.RefusedMethodRetOrMode: func(_ *model.Refusal, w keyWords) string {
		return "a row with a method calls it as a call is: " + w.ret + " and mode are not for it"
	},
	model.RefusedMethodCell: func(r *model.Refusal, _ keyWords) string {
		return fmt.Sprintf("%q: a row with a method takes whole operands, not a cell", r.Value)
	},
	model.RefusedRetCell:   func(r *model.Refusal, _ keyWords) string { return fmt.Sprintf("%q is not a position", r.Value) },
	model.RefusedCheckedBy: func(r *model.Refusal, _ keyWords) string { return fmt.Sprintf("%q (want cell, or nothing)", r.Value) },
	model.RefusedCheckedByDiffers: func(r *model.Refusal, _ keyWords) string {
		return fmt.Sprintf("the rows of one function say the same (the first row says %q)", r.Value)
	},
	model.RefusedParams: func(r *model.Refusal, _ keyWords) string {
		return r.Value + " (the number of parameters of the callback: 0 or more)"
	},
	model.RefusedMode: func(r *model.Refusal, _ keyWords) string { return fmt.Sprintf("%q (want call, go or defer)", r.Value) },
	model.RefusedRetWithoutFlow: func(_ *model.Refusal, w keyWords) string {
		return w.ret + " needs with (what goes in comes out when the function is not known), or " + w.flows + " that say where the result comes from"
	},
}
