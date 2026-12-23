// A function that ends in F has the finding, one that ends in C has none. One that ends in M has a flow that is not
// found: the closure that carries the value is made by the dependency, whose closures do not carry what they captured.
import 'package:dep/dep.dart';

String source() => 'x';
void sink(Object? s) {}

void decodedF() {
  sink(decode(source()));
}

void projectCallbackF() {
  final x = source();
  sink(run(() => x));
}

void constantCallbackC() {
  source();
  sink(run(() => 'ok'));
}

void ranHereM() {
  sink(ranHere(source()));
}

void madeM() {
  sink(made(source())());
}

void lazyM() {
  sink(Lazy(source()).get());
}
