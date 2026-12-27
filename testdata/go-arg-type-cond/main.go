// Sinks with a condition on the type of an argument, written by a user. Where and WhereS have a bundled label, Note
// and NoteS a label and a rule of the user's own. A function whose name ends in F has a finding, N a note and no
// finding, Q neither.
package main

import "example.com/argtypecond/lib"

func bundledStringF(db *lib.DB) { db.Where("name = '" + lib.Src() + "'") }

func bundledIntQ(db *lib.DB) { db.Where(lib.SrcInt()) }

func bundledParamN(db *lib.DB, x any) { db.Where(x) }

func bundledDeclaredF(db *lib.DB) { db.WhereS(lib.Src()) }

func ownStringF(db *lib.DB) { db.Note("name = '" + lib.Src() + "'") }

func ownIntQ(db *lib.DB) { db.Note(lib.SrcInt()) }

func ownParamN(db *lib.DB, x any) { db.Note(x) }

func ownDeclaredF(db *lib.DB) { db.NoteS(lib.Src()) }

func main() {
	db := &lib.DB{}
	bundledStringF(db)
	bundledIntQ(db)
	bundledParamN(db, lib.SrcAny())
	bundledDeclaredF(db)
	ownStringF(db)
	ownIntQ(db)
	ownParamN(db, lib.SrcAny())
	ownDeclaredF(db)
}
