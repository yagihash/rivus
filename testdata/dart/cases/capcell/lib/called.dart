// A function held in a field and called by another function keeps the fields of the record apart, as the direct call of the
// field does: the summary of the function that calls it moves what goes through at the same places. A function whose name
// ends in F has a flow, one that ends in C has none, and KnownC is a false positive that is known.
import 'lib.dart' show source, sink;

class Item {
  final String name, qty;
  Item({required this.name, required this.qty});
}

class Step {
  final Item Function(Item) fn;
  Step(this.fn);
  Item run(Item v) => fn(v);
}

class Outer {
  final Step step;
  Outer(this.step);
  Item go(Item v) => step.run(v);
}

Item swap(Item x) => Item(name: x.qty, qty: x.name);

void ranC() {
  final r = Step((x) => x).run(Item(name: source(), qty: 'q'));
  sink(r.qty);
}

void ranF() {
  final r = Step((x) => x).run(Item(name: source(), qty: 'q'));
  sink(r.name);
}

void ranWholeF() {
  final r = Step((x) => x).run(Item(name: 'n', qty: source()));
  sink(r.qty);
}

void ranSwapF() {
  final r = Step((x) => Item(name: x.qty, qty: x.name)).run(Item(name: source(), qty: 'q'));
  sink(r.qty);
}

void ranTearOffF() {
  sink(Step(swap).run(Item(name: source(), qty: 'q')).qty);
}

// Besides the functions of the cell, a call of a function value takes what goes in to the same place (the value may be a
// function that the cell does not hold): a function that swaps the fields leaves the source in both.
void ranSwapKnownC() {
  final r = Step((x) => Item(name: x.qty, qty: x.name)).run(Item(name: source(), qty: 'q'));
  sink(r.name);
}

void nestedRanC() {
  sink(Outer(Step((x) => x)).go(Item(name: source(), qty: 'q')).qty);
}

void nestedRanF() {
  sink(Outer(Step((x) => x)).go(Item(name: source(), qty: 'q')).name);
}

void stepsC() {
  final steps = [Step((x) => x), Step((x) => x)];
  var v = Item(name: source(), qty: 'q');
  for (final s in steps) {
    v = s.run(v);
  }
  sink(v.qty);
}

void stepsF() {
  final steps = [Step((x) => x), Step((x) => x)];
  var v = Item(name: source(), qty: 'q');
  for (final s in steps) {
    v = s.run(v);
  }
  sink(v.name);
}

void stepsSwapF() {
  final steps = [Step((x) => Item(name: x.qty, qty: x.name))];
  var v = Item(name: source(), qty: 'q');
  for (final s in steps) {
    v = s.run(v);
  }
  sink(v.qty);
}

// Where the value may be another function than those that are known (a parameter's, here), the function that calls it
// puts what goes through in one place: that other one may move a field to another (internal/taint/funcknown.go). Each
// case is given `swap` by its caller.
Item same(Item x) => x;

void defaultedF([Item Function(Item)? g]) {
  sink(Step(g ?? same).run(Item(name: source(), qty: 'q')).qty);
}

void defaultedCaller() => defaultedF(swap);

class Settable {
  Item Function(Item) fn = same;
  void use(Item Function(Item) f) {
    fn = f;
  }

  Item run(Item v) => fn(v);
}

void setterF(Item Function(Item) g) {
  final s = Settable();
  s.use(g);
  sink(s.run(Item(name: source(), qty: 'q')).qty);
}

void setterCaller() => setterF(swap);

// The function values are given to two functions on the way.
void nestedDefaultedF(Item Function(Item) g) {
  sink(Outer(Step(g ?? same)).go(Item(name: source(), qty: 'q')).qty);
}

void nestedDefaultedCaller() => nestedDefaultedF(swap);

// The other function need not be where the known one is: the callee reads all the places of an argument as one.
void defaultStepF(Step? st) {
  final s = st ?? Step(same);
  sink(s.run(Item(name: source(), qty: 'q')).qty);
}

void defaultStepCaller() => defaultStepF(Step(swap));

void condStepF(Step st, bool b) {
  final s = b ? Step(same) : st;
  sink(s.run(Item(name: source(), qty: 'q')).qty);
}

void condStepCaller() => condStepF(Step(swap), false);

void condStepC(bool b) {
  final s = b ? Step(same) : Step((x) => x);
  sink(s.run(Item(name: source(), qty: 'q')).qty);
}

Item pick(Map<String, Item Function(Item)> m, String k, Item v) => m[k]!(v);

void mapPickF(Item Function(Item) g, String k) {
  sink(pick({'a': same, 'b': g}, k, Item(name: source(), qty: 'q')).qty);
}

void mapPickCaller() => mapPickF(swap, 'b');

// A static field holds what any function put in it, also where the function that hands it on has not read it.
class Glob {
  static Step? cur;
}

void staticStepF() {
  sink((Glob.cur ?? Step(same)).run(Item(name: source(), qty: 'q')).qty);
}

void staticStepSetter() {
  Glob.cur = Step(swap);
  staticStepF();
}
