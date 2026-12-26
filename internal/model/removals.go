package model

// Removals are what a rule file takes out of what rivus ships, or may: the built-in rows and rules it cancels, the
// built-in rows it replaces, what it adds to built-in rows and rules that can hide a finding, and the places it says are
// no source. A row is named as the model files name it.
type Removals struct {
	CancelledRows  []RowName     `json:"cancelled_rows,omitempty"`
	CancelledRules []string      `json:"cancelled_rules,omitempty"`
	ReplacedRows   []ReplacedRow `json:"replaced_rows,omitempty"`
	ExtendedRows   []ExtendedRow `json:"extended_rows,omitempty"`
	ExtendedRules  []RuleCheck   `json:"extended_rules,omitempty"`
	// RemovedSources are the functions and fields that the file says `value_from: none` of (those whose replaced row
	// already says that it drops a source are not repeated). They are what can take a source away: the list does not say
	// that one was lost in this run.
	RemovedSources []RowName `json:"removed_sources,omitempty"`
}

// RowName is the function, type, field or marker of a row, in its language.
type RowName struct {
	Language string `json:"language"`
	Name     string `json:"name"`
}

// ReplacedRow is a built-in row that a row of the file replaced, with the facts of the built-in one that the row in use
// does not have (none: the replacement says all that was said).
type ReplacedRow struct {
	RowName
	Dropped []string `json:"dropped,omitempty"`
}

// ExtendedRow is a built-in row to which the file adds checks, or moves where the row has none.
type ExtendedRow struct {
	RowName
	Checks []string `json:"checks,omitempty"`
	Moves  bool     `json:"moves,omitempty"`
}

// RuleCheck is a check that the file makes a built-in rule hide on.
type RuleCheck struct {
	Rule  string `json:"rule"`
	Check string `json:"check"`
}
