// A closure that writes what it captured to the field `name` of a record, read at `.tag`: nothing flows (a function whose
// name ends in C). The same shape that writes `tag` has a flow (ends in F).
//
// A function whose name ends in KnownC is a known false positive: the value is a function that is read from a field and
// called more than once on a result of the call before (twice, or in a loop). The call of a function value that the cell
// of a field gives candidates for (funcCellCall) is also an unmodeled call (the value may be a function that was not put
// in the cell), and an unmodeled call takes the whole of its arguments to its result: the second call has `name` in its
// argument, and its result has the whole record, `tag` too. It is the same at every -k (the cause is not the cut of paths).
// The test says that they are found, so that a fix has to move them to C.
import 'lib.dart' show source, sink;
import 'stages.dart' show Rec, Stage, trimStage, markStage;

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

void twiceNameKnownC() {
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

void loopNameKnownC() {
  sink(callLoop(Box(markNameFn(source())), Rec('a', 'b')).tag);
}

void loopTagF() {
  sink(callLoop(Box(markTagFn(source())), Rec('a', 'b')).tag);
}

// The closures of a list that a function calls one after the other.
Rec runList(List<Stage<Rec>> l, Rec r) {
  var cur = r;
  for (final s in l) {
    cur = s(cur);
  }
  return cur;
}

void listNameKnownC() {
  sink(runList([markNameStage(source())], Rec('a', 'b')).tag);
}

void listTagF() {
  sink(runList([markStage(source())], Rec('a', 'b')).tag);
}
