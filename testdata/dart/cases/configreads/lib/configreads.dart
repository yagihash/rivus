// The environment is the deployment's value: what is given to the lookup (the name) does not come back out of it.
// A case is a function with a source; its name ends in F (a finding: the flow is real) or C (no finding).
// (cmd/rivus/configreads_test.go)
import 'dart:io';
import 'lib.dart';

void directF() {
  sink(source());
}

void environmentC() {
  final k = source();
  sink(Platform.environment[k]);
}

void environmentPlusC() {
  final k = source();
  sink(Platform.environment[k] ?? 'none');
}
