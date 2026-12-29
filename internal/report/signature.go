package report

// The results of a SignatureCheck.
const (
	// SignatureMismatch: the function has another type, and the entry is not used.
	SignatureMismatch = "mismatch"
	// SignatureUnverified: the type could not be held against the function's (Reason), and the entry is used.
	SignatureUnverified = "unverified"
)

// The reasons of SignatureUnverified, besides those of sigcheck (Index.Judge).
const (
	// SignatureLanguage: rivus does not check the signatures of the language (Rust).
	SignatureLanguage = "language_not_checked"
	// SignatureNoTypes: the program was not read with its types (-ir).
	SignatureNoTypes = "no_types"
	// SignatureMajors: the entry is for every major of a module (/v*), and the majors of the program do not agree.
	SignatureMajors = "mixed_majors"
)

// SignatureCheck is a model entry with a `signature` that was not found to be the function's. An entry whose function the
// program does not have is in UnmatchedRules instead.
type SignatureCheck struct {
	Result   string `json:"result"`
	Language string `json:"language"`
	Symbol   string `json:"symbol"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	// Signature is the type that the entry writes, and Actual the types that the function has (Result mismatch).
	Signature string   `json:"signature"`
	Actual    []string `json:"actual,omitempty"`
	Reason    string   `json:"reason,omitempty"`
}
