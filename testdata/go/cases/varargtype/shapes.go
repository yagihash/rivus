package varargtype

// The shapes of the slice of variadic arguments that the places are read from, or cannot be.

func shapes(s []any, k int, v any) {
	db.Second()
	db.Second(1, 2)
	db.Second([]any{v, 2}...)
	db.Second([]any{1: v}...)
	db.Second([]any{1, v}[1:]...)
	db.Second([]any{1, v}[:]...)
	db.Second(s...)
	db.Second(nil...)
	var arr [2]any
	arr[1] = v
	db.Second(arr[:]...)
	moved := []any{1, 2}
	moved[k] = v
	db.Second(moved...)
	used := []any{1}
	_ = len(used)
	db.Second(used...)
	twice := arr[:]
	db.Second(twice...)
	db.Second(twice...)
}
