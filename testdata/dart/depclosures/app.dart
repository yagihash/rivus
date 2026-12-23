// A function that ends in F has the finding, one that ends in C has none. One that ends in M has a flow that is not
// found: the closure that carries the value is one that the dependency returns or stores, or one that it makes in a
// recursion, which carry nothing.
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

void ranHereF() {
  sink(ranHere(source()));
}

void wrappedF() {
  final x = source();
  sink(wrap(() => x));
}

void wrappedC() {
  source();
  sink(wrap(() => 'ok'));
}

void wrappedTwiceF() {
  final x = source();
  sink(wrapTwice(() => x));
}

void zonedF() {
  final x = source();
  sink(zoned(() => x));
}

void triedF() {
  final x = source();
  sink(tried(() => x));
}

void appliedF() {
  sink(applied((s) => s, source()));
}

void appliedC() {
  sink(appliedOther((s) => 'ok', source()));
}

void madeM() {
  sink(made(source())());
}

void lazyM() {
  sink(Lazy(source()).get());
}

void relayedM() {
  sink(relayed(source()));
}
