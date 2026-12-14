// Package key is in a directory whose name has a dot ("dot.v1"), so that the path of its type, and the name of the
// instance of slices.Sorted that the type makes, has a dot in the middle of the path as well as before the type name.
package key

// Key is ordered, so that slices.Sorted accepts it.
type Key string
