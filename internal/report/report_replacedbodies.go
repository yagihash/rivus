package report

// ReplacedBodies is what the rows of the rule files with replaces_bodies took out of the program.
type ReplacedBodies struct {
	// Functions is how many functions were left out, the closures made in them included: a call of one is the model's row.
	Functions int `json:"functions"`
	// ReachedOnlyFromReplaced is how many named functions of the project are called by nothing but the functions that were
	// left out. They are analysed all the same: they cannot be told from the functions that are called from outside.
	ReachedOnlyFromReplaced int `json:"reached_only_from_replaced,omitempty"`
	// UnmatchedRows are the rows that stand for bodies and met no function of the program.
	UnmatchedRows []ReplacedRow `json:"unmatched_rows,omitempty"`
}

// ReplacedRow is a row as its rule file has it.
type ReplacedRow struct {
	Symbol string `json:"symbol"`
	File   string `json:"file"`
}
