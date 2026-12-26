package model

// Removals are what a rule file takes out of what rivus ships: the built-in rows and rules it cancels, and the built-in
// rows it replaces. A row is named as the model files name it.
type Removals struct {
	CancelledRows  []RowName     `json:"cancelled_rows,omitempty"`
	CancelledRules []string      `json:"cancelled_rules,omitempty"`
	ReplacedRows   []ReplacedRow `json:"replaced_rows,omitempty"`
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
