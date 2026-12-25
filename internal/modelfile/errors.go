package modelfile

import (
	"fmt"
	"strings"
	"unicode"
)

// Code names one kind of error. testdata/errors.md lists every code and what it means; a test holds the two together.
type Code string

// The codes.
const (
	CodeSyntax                  Code = "E-syntax"
	CodeValue                   Code = "E-value"
	CodeMissingField            Code = "E-missing-field"
	CodeUnknownField            Code = "E-unknown-field"
	CodeOldFormat               Code = "E-old-format"
	CodeUnknownLabel            Code = "E-unknown-label"
	CodeLabelWrongRole          Code = "E-label-wrong-role"
	CodeLabelName               Code = "E-label-name"
	CodeLabelRoleConflict       Code = "E-label-role-conflict"
	CodePrefixMatchesNothing    Code = "E-prefix-matches-nothing"
	CodePosition                Code = "E-position"
	CodePositionUnimplemented   Code = "E-position-unimplemented"
	CodeNotYetUsable            Code = "E-not-yet-usable"
	CodeSignatureSyntax         Code = "E-signature-syntax"
	CodeUnknownCondition        Code = "E-unknown-condition"
	CodeConditionField          Code = "E-condition-field"
	CodeEmptyList               Code = "E-empty-list"
	CodeUnknownPair             Code = "E-unknown-pair"
	CodeDuplicatePair           Code = "E-duplicate-pair"
	CodeDuplicateRule           Code = "E-duplicate-rule"
	CodeDuplicateRow            Code = "E-duplicate-row"
	CodeNoExtendTarget          Code = "E-no-extend-target"
	CodeNoCancelTarget          Code = "E-no-cancel-target"
	CodeExtendCancelled         Code = "E-extend-cancelled"
	CodeBodiesConflict          Code = "E-bodies-conflict"
	CodeKeyConflict             Code = "E-key-conflict"
	CodeMovesConflict           Code = "E-moves-conflict"
	CodeValueFromConflict       Code = "E-value-from-conflict"
	CodeVersionRange            Code = "E-version-range"
	CodeBundledReplaceUnchecked Code = "E-bundled-replace-unchecked"
	CodeUserOnly                Code = "E-user-only"
	CodeBundledOnly             Code = "E-bundled-only"
	CodeNoCurrentForm           Code = "E-no-current-form"
)

// Error is one thing that is wrong in one file.
type Error struct {
	Code Code
	File string
	Line int // 0 where the whole file is meant
	What string
	Fix  string
}

// Error is one line. A file name and the words of a file can hold anything: control characters are escaped here, where
// the text leaves.
func (e *Error) Error() string {
	at := e.File
	if e.Line > 0 {
		at = fmt.Sprintf("%s:%d", e.File, e.Line)
	}
	return printable(fmt.Sprintf("%s: %s: %s; %s", at, e.Code, e.What, e.Fix))
}

func printable(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			fmt.Fprintf(&b, "\\u%04x", r)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Errors is everything that is wrong with a set of files, so that a writer can fix it in one go.
type Errors []*Error

// Error is one line for each.
func (es Errors) Error() string {
	lines := make([]string, len(es))
	for i, e := range es {
		lines[i] = e.Error()
	}
	return strings.Join(lines, "\n")
}
