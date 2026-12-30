package model

import "fmt"

// ItemKind says what the name of an ItemError is the name of.
type ItemKind string

// The kinds, by the word that a sentence says before the name.
const (
	ItemFunction ItemKind = "function"
	ItemPackage  ItemKind = "package"
	ItemType     ItemKind = "type"
	ItemRecord   ItemKind = "checked package" // a record of VerifiedVersions
)

// ItemError is an error of Build about an item of a set that only the items together show. It has the name of the item and
// no number: the set is made of files, and a user knows the name and, from the reader of the file, the line.
type ItemError struct {
	Kind ItemKind
	Name string
	Err  error // without the name
}

func (e *ItemError) Error() string { return fmt.Sprintf("%s %q: %v", e.Kind, e.Name, e.Err) }

func (e *ItemError) Unwrap() error { return e.Err }
