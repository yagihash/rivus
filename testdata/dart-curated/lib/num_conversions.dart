import 'lib.dart';

// `num.toInt` hands the value on in another form: the model of dart-misc.yaml says the result is made of the receiver,
// so the call leaves no uncertainty (it was a dynamic_dispatch with no model before).

void num_to_int() {
  final num n = int.parse(source()); // @source(num-to-int)
  sink(n.toInt()); // @sink(num-to-int)
}
