import 'lib.dart';

// The flows through `num.toInt` (the model of dart-misc.yaml says the result is made of the receiver). A number is not
// followed unless -numeric-taint is given, so the test of this directory runs with it (cmd/rivus/dart_numeric_test.go);
// the same code in testdata/dart-curated is run without it, and holds only that the call is not an unknown callee.

void num_to_int() {
  final num n = int.parse(source()); // @source(to-int)
  sink(n.toInt()); // @sink(to-int)
}

void num_to_int_clean() {
  final num n = int.parse('7');
  sink(n.toInt()); // @sink(none)
}
