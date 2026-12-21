// Package runsite says where the body of a Dart generator or of a function that a consumer runs is run: at the loop (or the
// await, or the consumer's call) that takes the elements, not at the call that made the Iterable or the Stream. The call graph
// (graphdb) writes its edges there, and the paths of the taint analysis put their hops there, so both read one answer.
package runsite
