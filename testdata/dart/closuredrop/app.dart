import 'package:dep/dep.dart';

// A function that ends in F has a finding, one that ends in N has none and a capture_unbound note on the call, one that
// ends in C has neither (a constant is given, or nothing is dropped).

String source() => '';
void sink(String s) {}
void apply(String a, void Function(String) f) => f(a);

void nestedReadN() {
  sink(nestedRead(source()));
}

void nestedLocalN() {
  sink(nestedLocal(source()));
}

void nestedWriteN() {
  sink(nestedWrite(source()));
}

void viaKeepsN() {
  sink(viaKeeps(source()));
}

void viaHolderN() {
  sink(viaHolder(source()));
}

void viaStoredN() {
  sink(viaStored(source()));
}

void viaHolderArgF() {
  sink(viaHolderArg(source()));
}

void passedF() {
  sink(passed((v) => v, source()));
}

// closures of the project that capture a variable and are captured by another closure are followed
void nestedVarF() {
  var x = '';
  var put = (String v) {
    x = v;
  };
  var outer = (String v) => put(v);
  apply(source(), outer);
  sink(x);
}

void nestedConstC() {
  sink(nestedConst(source()));
}

void hereF() {
  sink(here(source()));
}

void constantC() {
  sink(viaKeeps('k'));
  sink(nestedRead('k'));
}
