import 'lib.dart';

// `num.toInt` hands the value on in another form: the model of dart-misc.yaml says the result is made of the receiver,
// so the call leaves no uncertainty (it was a dynamic_dispatch with no model before). No flow is annotated: the run of
// this project does not follow a number (no -numeric-taint), and the bench of rivus-bench, which does, counts the flows.

void num_to_int() {
  final num n = int.parse(source());
  sink(n.toInt());
}
