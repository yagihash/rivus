package taint

// valueElemsDetail is the text of the uncertainty of a call of a function value read from a slice, or received from a
// channel, of the function that may hold more than one value (ir.Callee.ValueElems): the candidates are the functions put
// in it, and which one is read is not told apart. A closure made in a loop is one function, with the values that every
// iteration gave it.
const valueElemsDetail = "the called value is an element of a slice or a channel of the function, which holds more than one value: which one is called is not told apart (the closures made in a loop are taken with the values of every iteration)"
