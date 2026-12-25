// Package probe analyses chosen functions of a library, with what they call and nothing else, and compares what their
// bodies do with what the rows of a model say: which parameter reaches which result, parameter, package variable or
// sink. It is a tool for whoever writes rows; the analyze command does not use it.
//
// A verdict is a fact about the analysis, not about the code. "Not in the body" is said only where the analysis could
// tell every flow of the parameter: a function without a body, a parameter whose data is passed to a call that is not
// read, a parameter that is a number or a bool or whose data becomes one (a parse, a conversion), text that a model reads
// into a struct without saying where it goes (time.Parse), a summary that was cut short and the like are "cannot confirm", which is neither agreement nor disagreement.
//
// The length of a value (len) and a comparison with == are not its data, as in analyze without -numeric-taint: what is made
// of them is "not in the body", and a "pure" row agrees. A comparison made by a call of a library (strings.HasPrefix) is
// "cannot confirm". One character read out of a text is followed, as in analyze for Go.
//
// Positions are compared whole: the paths, cells and fields below a parameter or a result are not told apart, and
// labels are not compared (a sanitizer row is compared by where the data goes). A call through an interface reaches the
// implementations that the loaded program has, as it does in analyze.
package probe
