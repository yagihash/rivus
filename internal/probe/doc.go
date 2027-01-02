// Package probe analyses chosen functions of a library, with what they call and nothing else, and compares what their
// bodies do with what the rows of a model say: which parameter reaches which result, parameter, package variable or
// sink. It is a tool for whoever writes rows; the analyze command does not use it.
//
// A verdict is a fact about the analysis, not about the code. A flow that the analysis found by a way that rests on no
// guess (no note of a call without a model or a body, of a function value that is not known or of a construct that is not
// followed) is compared, whatever else of the parameter cannot be told; one that has only a guessed way is "cannot
// confirm". "Not in the body" is said only where the analysis could tell every flow of the parameter: a function without
// a body, a parameter whose data is passed to a call that is not read, a parameter whose data becomes a number or a bool
// (a parse, a conversion), text that a model reads into a struct without saying where it goes (time.Parse), a summary
// that was cut short and the like are "cannot confirm", which is neither agreement nor disagreement. One path is kept for
// an element, the shortest, so a flow that also has a longer way without a guess can be "cannot confirm".
//
// The bodies are analysed with the built-in rows, but not with those that say where data goes through a function with a
// body in a probed package: such a row would answer for itself, or for the row of a caller. Rows of other packages stand
// as in analyze, and so do rows of sinks and sources, and the rows of a function without a body (Report.NoBody). A flow
// that a row says and the bodies alone do not show, but do with those rows (a pointer that is kept and written through by
// a later call), is "cannot confirm" with that reason, not "not in the body".
//
// A flow that no row says and that only goes into a sync.Pool that the package keeps to itself (an unexported variable or
// field) is "cannot confirm" with that reason (Entry.Reason): the pool is a work area, and what another function of the
// package takes out of it is not a flow of this one. Data that is also kept elsewhere, or put into a pool that another
// package can reach, stays "not in the row". So is a flow that only writes an unexported package variable that no loaded
// function reads. Entry.Notes are the kinds of uncertainty on the ways of a flow that the rows
// do not say.
//
// A flow from a number or a bool (not a character) is not compared without Config.Numeric ("number argument"), unless the
// row of the function has NumericFlows: then they are compared with the flows.
//
// The targets are analysed in batches, those that add the least to what the initializers reach first, so that a limit cuts
// those that reach what is heavy and not the others (batch.go). What the engine gathers from the whole program is gathered from the
// part of the graph of the batch.
//
// Each compares all that rows name, package by package, each in a process of its own with limits of time and memory, and
// says which were cut. The functions that were cut are compared once more trusting the rows of what they call, and that is
// said apart (trust.go). A package that cannot be loaded in the module (a library that it does not require) is said so, by
// name, and a package written with /v* is probed for each major that the module requires (load.go). What it reads of the standard library is the package and the packages that the named functions
// call, without the machinery (stdCallees).
//
// With Config.Numeric the bodies are analysed as analyze does with -numeric-taint, and the NumericFlows of the rows are
// compared as well as their flows. What a body or a row has only for that flag is marked as a flow of numbers. Numbers,
// bools, lengths and comparisons are then followed; data that becomes a number or a bool by a call whose built-in row
// says nothing of it (strings.Count) is still "cannot confirm". The next paragraph is about the comparison without the
// flag.
//
// The length of a value (len) and a comparison with == are not its data, as in analyze without -numeric-taint: what is made
// of them is "not in the body", and a "pure" row agrees. A comparison made by a call of a library (strings.HasPrefix) is
// "cannot confirm". One character read out of a text is followed, as in analyze for Go.
//
// Positions are compared whole: the paths, cells and fields below a parameter or a result are not told apart (a flow that
// the rows say of a field only is marked so: Entry.FieldsOnly), and
// labels are not compared (a sanitizer row is compared by where the data goes). A call through an interface reaches the
// implementations that the loaded program has, as it does in analyze.
package probe
