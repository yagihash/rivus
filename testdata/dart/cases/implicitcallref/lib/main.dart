// An object that has `call` put into a variable of a function type (an implicit call reference, `ImplicitCallReference`):
// the extractor writes it as the tear-off `o.call` (extractor/dart/lib/exprs.dart), so the call of the variable reaches `call`.
// A function whose name ends in N has a finding, one that ends in C has none (the flow would be a false positive).
// (cmd/rivus/dart_implicit_call_ref_test.go)
import 'far.dart';
import 'lib.dart';

class Echo {
  String call(String s) => s;
}

class Drop {
  String call(String s) => 'y';
}

abstract class Fn {
  String call(String s);
}

class EchoFn extends Fn {
  @override
  String call(String s) => s;
}

class DropFn extends Fn {
  @override
  String call(String s) => 'y';
}

// --- one class: the call reaches its `call` ---

void echoN() {
  final o = Echo();
  final String Function(String) f = o;
  sink(f(source()));
}

void dropC() {
  final o = Drop();
  final String Function(String) f = o;
  sink(f(source()));
}

// a parameter of a function type given the object
String apply(String Function(String) g, String s) => g(s);

void argN() {
  sink(apply(Echo(), source()));
}

void argC() {
  sink(apply(Drop(), source()));
}

// --- two classes that have `call`: the call has both as candidates ---

void twoN(bool c) {
  String Function(String) f = Drop();
  if (c) f = Echo();
  sink(f(source()));
}

void superN(bool c) {
  final Fn o = c ? EchoFn() : DropFn();
  final String Function(String) f = o;
  sink(f(source()));
}

// --- a class of another file: the bound function is at the place of its `call` there ---

void farN() {
  final String Function(String) f = Far();
  sink(f(source()));
}

// --- a method of the SDK as a value: the receiver is what the function returns ---

void sdkN() {
  final String Function() f = source().trim;
  sink(f());
}

void sdkC() {
  final String Function() f = 'y'.trim;
  sink(f());
}
