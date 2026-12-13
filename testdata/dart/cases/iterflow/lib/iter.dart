// How a value moves through the Iterable methods whose model says `args` flows to the result (`followedBy`, `expand`, `fold`,
// `reduce`), where the callback of the last three is known and where it is not (a function value of a parameter: the call is
// assumed, and the finding of a flow that goes through it says so). A function whose name ends in F has a flow that is found, C has none.
// (cmd/rivus/dart_iterflow_test.go)
import 'lib.dart';

// the elements of the argument are in the result
void followedByArgF() {
  sink(['a'].followedBy([source()]).first);
}

// the elements of the receiver are in the result
void followedByRecvF() {
  sink([source()].followedBy(['a']).first);
}

// nothing of the source is in the result
void followedByC() {
  source();
  sink(['a'].followedBy(['b']).first);
}

// a callback that is known
void expandF() {
  sink([source()].expand((x) => [x]).first);
}

void foldInitF() {
  sink(['a'].fold<String>(source(), (a, x) => a));
}

void foldElemF() {
  sink([source()].fold<String>('', (a, x) => x));
}

void reduceF() {
  sink([source(), 'y'].reduce((a, b) => a));
}

// the callback is a parameter: nothing says what is called, the flow is kept and the finding says the call was assumed
void expandUnknownF(Iterable<String> Function(String) f) {
  sink([source()].expand(f).first);
}

void foldUnknownF(String Function(String, String) f) {
  sink([source()].fold<String>('', f));
}

// the initial value goes to the result by the model, not through the callback: the finding does not say a call was assumed
void foldInitUnknownF(String Function(String, String) f) {
  sink(['a'].fold<String>(source(), f));
}

void reduceUnknownF(String Function(String, String) f) {
  sink([source(), 'y'].reduce(f));
}

void main() {
  followedByArgF();
  followedByRecvF();
  followedByC();
  expandF();
  foldInitF();
  foldElemF();
  reduceF();
  expandUnknownF((x) => [x]);
  foldUnknownF((a, x) => x);
  foldInitUnknownF((a, x) => a);
  reduceUnknownF((a, b) => a);
}
