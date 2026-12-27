package taint

import "testing"

// maps.DeleteFunc and maps.EqualFunc give the keys and the values apart, as a range over the map does.
func TestMapsCallbacksGetTheKeysAndTheValues(t *testing.T) {
	checkCase(t, "callbackmaps")
}
