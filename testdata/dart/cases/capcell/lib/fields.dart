// A closure that writes what it captured to the field `name` of a record, read at `.tag`: nothing flows (a function whose
// name ends in C). The same shape that writes `tag` has a flow (ends in F).
//
// A call of a function value that the cell of a field gives candidates for (funcCellCall) keeps the paths of its arguments
// in its result: the value read from a field and called more than once on a result of the call before (twice, or in a loop)
// does not take `name` to `tag` (twiceNameC, loopNameC).
//
// A function whose name ends in KnownC is a known false positive: the closures of a list called one after the other
// through a method (Stage.call) take the whole record to the result. The test says that it is found, so that a fix has to
// move it to C.
import 'lib.dart' show source, sink;
import 'stages.dart' show Rec, Stage, Pipe, runList, trimStage, markStage;

Stage<Rec> markNameStage(String extra) {
  Rec mark(Rec r) => r.copy(name: '${r.name}/$extra');
  return Stage<Rec>('mark', mark);
}

Rec Function(Rec) markNameFn(String extra) {
  Rec mark(Rec r) => r.copy(name: extra);
  return mark;
}

// One call of the value: the call has no earlier result in its argument, so it is not a false positive.
void directNameC() {
  sink(markNameStage(source())(Rec('a', 'b')).tag);
}

void directTagF() {
  sink(markStage(source())(Rec('a', 'b')).tag);
}

void thenNameC() {
  final s = trimStage().then(markNameStage(source()));
  sink(s(Rec('a', 'b')).tag);
}

// The value in a field, called twice.
class Box {
  final Rec Function(Rec) fn;
  Box(this.fn);
}

Rec callTwice(Box b, Rec r) => b.fn(b.fn(r));

void twiceNameC() {
  sink(callTwice(Box(markNameFn(source())), Rec('a', 'b')).tag);
}

Rec Function(Rec) markTagFn(String extra) {
  Rec mark(Rec r) => r.copy(tag: extra);
  return mark;
}

void twiceTagF() {
  sink(callTwice(Box(markTagFn(source())), Rec('a', 'b')).tag);
}

// The value in a field, called in a loop on its own result.
Rec callLoop(Box b, Rec r) {
  var cur = r;
  for (var i = 0; i < 2; i++) {
    cur = b.fn(cur);
  }
  return cur;
}

void loopNameC() {
  sink(callLoop(Box(markNameFn(source())), Rec('a', 'b')).tag);
}

void loopTagF() {
  sink(callLoop(Box(markTagFn(source())), Rec('a', 'b')).tag);
}

// The closures of a list that a function calls one after the other (runList of stages.dart).
void listNameKnownC() {
  sink(runList([markNameStage(source())], Rec('a', 'b')).tag);
}

void listTagF() {
  sink(runList([markStage(source())], Rec('a', 'b')).tag);
}

// A Pipe of a stage made by `then` that writes `name`, read at `.tag`: nothing flows, and the default depth, -k 2 to -k 5 and
// -numeric-taint report it (a known false positive; -k 8 does not). Its name ends in KnownC, and the test says at which depths it is found.
void pipeThenNameKnownC() {
  final p = Pipe<Rec>([trimStage().then(markNameStage(source()))]);
  sink(p.run(Rec('a', 'b')).tag);
}
