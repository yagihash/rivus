// Package callbackrange gives a function functions of several arities: which of their parameters a row that names a
// range of arguments makes a source.
package callbackrange

// Handle stands for a library function that calls what it is given.
func Handle[F any](f F) {}

func none() {}

func one(a0 string) {}

func two(a0, a1 string) {}

func three(a0, a1, a2 string) {}

func twelve(a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11 string) {}

// Register gives each function to Handle.
func Register() {
	Handle(none)
	Handle(one)
	Handle(two)
	Handle(three)
	Handle(twelve)
}
