/// Calls the functions of dep, and ones of its own with the same bodies. The function named …A passes the input as a,
/// the one named …B as b.
library;

import 'package:dep/dep.dart' as dep;

String source() => 'x';
void sink(String s) {}
bool pick() => true;

String direct(String a, String b) => b;

class T {
  String method(String a, String b) => b;
}

String first(String a, String b) => b;

String second(String a, String b) => b;

void depDirectA() {
  sink(dep.direct(source(), ''));
}

void depMethodA() {
  sink(dep.T().method(source(), ''));
}

void depValueA() {
  var f = dep.first;
  if (pick()) f = dep.second;
  sink(f(source(), ''));
}

void depDirectB() {
  sink(dep.direct('', source()));
}

void depMethodB() {
  sink(dep.T().method('', source()));
}

void depValueB() {
  var f = dep.first;
  if (pick()) f = dep.second;
  sink(f('', source()));
}

void ownDirectA() {
  sink(direct(source(), ''));
}

void ownMethodA() {
  sink(T().method(source(), ''));
}

void ownValueA() {
  var f = first;
  if (pick()) f = second;
  sink(f(source(), ''));
}

void ownDirectB() {
  sink(direct('', source()));
}

void ownMethodB() {
  sink(T().method('', source()));
}

void ownValueB() {
  var f = first;
  if (pick()) f = second;
  sink(f('', source()));
}

// the flow goes through a field that the body of parse writes and the row of text reads
void depChain() {
  sink(dep.parse(source()).text());
}

// the function is read from a global that another function writes: nothing but its cell tells which it is. Only the
// body writes into the list.
void Function(List<String>, String)? stored;

void store() {
  stored = dep.put;
}

void cell() {
  store();
  final to = <String>[];
  stored!(to, source());
  sink(to.first);
}

// a function of the project is given to a function of the dependency
void given() {
  dep.apply((s) => s, '');
}
