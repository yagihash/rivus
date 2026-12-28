package ir

import "strings"

// MayRunSDKImpl says that a call through an interface may run an implementation of the Dart SDK: the member is one the SDK
// declares, and the receiver is not known to be of a type from outside it. symbol is the callee's and recv the static type of
// the receiver. Not the member of a `dynamic` receiver (dart:core#dynamic.name), which is a name and no member of the SDK.
// Not a receiver whose static type is a class of the code or of a package, also where it inherits the member from the SDK
// (MapBase.values): no value of the SDK has that type.
func MayRunSDKImpl(symbol string, recv TypeID) bool {
	if !strings.HasPrefix(symbol, "dart:") || strings.HasPrefix(symbol, "dart:core#dynamic.") {
		return false
	}
	return !strings.HasPrefix(string(recv), "package:") && !strings.HasPrefix(string(recv), "file:")
}
