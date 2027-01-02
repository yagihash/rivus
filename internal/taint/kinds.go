package taint

import "strings"

// KindInfo is one row of the table of the kinds of uncertainty.
type KindInfo struct {
	Kind string
	// Attributable is the attributable_to of the kind (AttributableTarget, AttributableRivus or AttributableMixed). The one
	// kind that has two values says so in Doc: a dynamic_dispatch that has no candidate is the rivus' (calls.go).
	Attributable string
	// Doc is one sentence, in plain English, of what the kind says.
	Doc string
}

// Kinds is the one table of the kinds of uncertainty: the value of attributable_to of each kind (attributable reads it) and
// what the kind says. KindsTable makes a table from it, and TestKindsTableCoversConstants holds that every Kind constant has a row.
// To add a kind: the constant (result.go), a row here, the record of the shape of the result
// (internal/report/testdata/result_shape.txt), and the table of the document.
var Kinds = []KindInfo{
	{KindConfigRead, AttributableTarget, "The value is read from configuration, and its origin is outside the code that was read."},
	{KindExportedAPIParam, AttributableTarget, "An argument of an exported function of a library: the origin of the value is the caller (outside the code that was read)."},
	{KindGlobalVar, AttributableTarget, "The value comes from a package variable, and the places that write to it are listed."},
	{KindReflection, AttributableTarget, "Reflection: what happens is decided at run time."},
	{KindFFIBoundary, AttributableTarget, "The call leaves the language (cgo or a function of another language)."},
	{KindStoredDataBoundary, AttributableTarget, "A write to or a read from a data store: the origin of a value read back is not followed."},
	{KindMissingSource, AttributableTarget, "Part of the target code is missing (generated code that was not generated, a package that cannot be loaded, and so on)."},
	{KindDynamicDispatch, AttributableMixed, "The callee is decided at run time (with no candidate it is a limit of rivus, so rivus is the attribution; a call with one candidate that decides it is not shown in a finding or a path). Also where the type of an operand is decided at run time and decides whether the call is a sink (Go: a write to an `io.Writer` that is not made in the function, may be an `http.ResponseWriter`, and is not decided by the callers; and Go: a row of a model writes to the content of a value that is or may be an `http.ResponseWriter`, as through a `bufio.Writer` that wraps it, and no row makes that write a sink; the detail ends with `was not taken as a sink`). On a finding of a sink whose condition is on the type of a variadic argument: the arguments are passed on as a slice and neither the call nor the callers say what that one is, so the call is taken as a sink (the detail ends with `is taken as a sink`). On a finding: the writer may be a value made elsewhere, so the `Content-Type` set on the responses that are seen does not say what it is."},
	{KindAssumedCall, AttributableMixed, "A closure whose caller is not visible was treated as called where it was made."},
	{KindPossiblePanic, AttributableMixed, "A deferred function may read an old value (Go): the variable is overwritten before every return, but a call or an instruction before that may panic or end the goroutine, and the deferred function then reads what the variable held. If you know that none of them can, this finding does not happen."},
	{KindPointerAlias, AttributableRivus, "A path goes through a write or a read through a pointer that rivus cannot pin to one object: approximated by an alias, or walking a linked structure."},
	{KindFuncValueIntoDependency, AttributableRivus, "A function value of the code under analysis is passed to a function of a dependency that has no row that calls it (no model; or a body that is not read), and a flow in which the dependency calls it may not be followed."},
	{KindUnresolvedCallee, AttributableMixed, "The callee of a function value is decided at run time and the candidates could not be narrowed down."},
	{KindConcurrency, AttributableMixed, "A place that depends on the order of execution (goroutine, channel, callback): the order is not modelled (it is shown as reference information that does not affect the verdict, in `reference_notes` of the step of a path; a read whose sink the summary cannot carry to a later caller, because the cell that the sink reads is still empty and the caller fills it, is also in the top-level `uncertainties`)."},
	{KindUnmodeledLibraryCall, AttributableRivus, "A library call has no model, so how taint passes through it is not known."},
	{KindDependencyBodyUnread, AttributableRivus, "Among the candidates of a call of an interface that has a model there was a dependency function whose body was not read."},
	{KindProjectBodyUnread, AttributableRivus, "The extractor could not read the body of a function of the project."},
	{KindOverwriteUnresolved, AttributableRivus, "A copy of what a parameter points to was written back there (`b := *a; …; *a = b`) before this read, and whether the copy had written the part that is read is not told: what the caller held there may be gone."},
	{KindModelApproximation, AttributableRivus, "The flow model declares itself an approximation."},
	{KindContextDependentSanitizer, AttributableTarget, "The value passed an escaping function, and whether it is harmless depends on the output context (body, attribute value, URL, script, style sheet). It may be dangerous in this context."},
	{KindNumericStop, AttributableRivus, "The data of the source became a number or a bool, and it is not followed from there (the default)."},
	{KindUnsupported, AttributableRivus, "A construct that the extractor could not lower, a library's call back into the program that is not followed (Go: `http.Client` with a `RoundTripper` of the program), or a write that is not followed (to an object a closure captured, Dart; to a writer held in a field of a parameter that may hold what rivus did not see put there, or to a writer read through a pointer or from a captured variable that the function does not know the content of, or through an interface held in a field of a parameter or a receiver (where a method or function handed the struct also fills that field with an object it makes, a read through the field does see the write), or through an object that a closure put a captured pointer into, such as by an option function, which is noted at that store, Go and Dart), or what a getter of a dynamic value that may be an Iterable hands out (first, last, single) where an Iterable of the program's own computes it, or a variable assigned after a closure that reads it after an awaited call (Dart), or what an exception of a function of the Dart SDK may carry of what it was given, where a catch reads it and no model says what it carries (`to: throw`), or a write through a reference whose objects rivus cannot all tell (Go and Dart: taken from a package variable, a type assertion or what a function returns; in Go also through an interface value that was put in a variable, a field or an element and that a called function or a model writes through, out of an object that a function made of what rivus cannot tell, or through what a branch chooses among the results of rows with `alias`; in Dart also from a field typed by a type parameter or a kept sink or controller), so another name of the object may not see it: what happens there is not in the analysis, or only in part."},
	{KindContainerImprecision, AttributableRivus, "The elements of a container are not told apart (recorded only where it affected a conclusion)."},
	{KindDepthLimit, AttributableRivus, "The analysis was cut by a limit or by time (the reason is in detail)."},
	{KindAccessPathTruncated, AttributableRivus, "A path goes through an access path that was cut at the depth limit, and everything below the cut was treated as tainted."},
	{KindCharTransform, AttributableRivus, "A value read as one character from a string (or derived from it) went into a place of a number or a bool (with `-char-taint`)."},
	{KindRecursionApproximation, AttributableRivus, "A group of recursive functions did not reach a fixed point and stopped at an approximation."},
	{KindFieldImprecision, AttributableRivus, "Taint that cannot be said to be in the field reached a sink that names a field, or moved by a flow that starts at one (`from: arg0.Field`)."},
	{KindFieldUnresolved, AttributableRivus, "The field that a sink or a move names is not in the program (a misspelling, for example; a sink of Go reads a field that the type of the value declares, used or not), or a move names one that the type of the value does not declare or cannot place, so the value was read or written as a whole."},
	{KindNamedUnresolved, AttributableRivus, "The argument name that the sink gave with `named:` is in no call of the program, so the call was treated as a whole."},
	{KindGlobalHoldsNothing, AttributableRivus, "A function wrote taint into a variable that a rule declared to hold nothing (one per variable)."},
	{KindReceivedValueSent, AttributableRivus, "A received value is passed as it is to a sink that reads a field which the row of its type says is usually empty then (`empty_when_received`), so no finding is made; the sender can still fill the field (the host of an HTTP request in absolute form), which matters where the program relays what it receives. One per call; it can stand beside a finding at that call about a value that was written."},
	{KindGuardedByCheck, AttributableTarget, "Before the sink, the path has a branch that tests the tainted value and does not go on to the sink on one side (`guarded_by` of the finding names them). Whether the check is enough is for the reader: it is not a sanitizer."},
	{KindClosedWorldAssumed, AttributableTarget, "A call of a member of a class that has one candidate was made a direct call, but there is evidence in what was read that code that could not be read may inherit the class (a part that is missing, a package_config.json that is missing or old, a dependency that was refused, a file that was not read because a conditional import did not choose it)."},
}

// KindsTable is the table of Kinds (kind, attributable_to, the sentence) as a document can hold it.
func KindsTable() string {
	var b strings.Builder
	b.WriteString("| kind | attributable_to | description |\n|---|---|---|\n")
	for _, k := range Kinds {
		b.WriteString("| `" + k.Kind + "` | " + k.Attributable + " | " + k.Doc + " |\n")
	}
	return b.String()
}
