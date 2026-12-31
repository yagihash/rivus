// A function whose name ends in F has a flow, one that ends in C has none: the other side of the same write.
import 'impls.dart';
import 'lib.dart';

void twoF() {
  final n = pickTwo(1);
  n.meta().v = source();
  sink(n.meta().v);
}

void twoC() {
  final n = pickTwo(1), o = pickTwo(2);
  n.meta().v = source();
  sink(o.meta().v);
}

void threeF() {
  final n = pickThree(1);
  n.meta().v = source();
  sink(n.meta().v);
}

void threeC() {
  final n = pickThree(1), o = pickThree(2);
  n.meta().v = source();
  sink(o.meta().v);
}

void oneFieldF() {
  final n = pickOne(1);
  n.meta().v = source();
  sink(n.meta().v);
}

void oneFieldC() {
  final n = pickOne(1), o = pickOne(2);
  n.meta().v = source();
  sink(o.meta().v);
}

void allFreshC() {
  final n = pickFresh(1);
  n.meta().v = source();
  sink(n.meta().v);
}

void eightF() {
  final n = pickEight(1);
  n.meta().v = source();
  sink(n.meta().v);
}

void eightC() {
  final n = pickEight(1), o = pickEight(2);
  n.meta().v = source();
  sink(o.meta().v);
}

// Past the implementations that are asked: the flow is not seen, and the calls say so.
void nineNoted() {
  final n = pickNine(1);
  n.meta().v = source();
  sink(n.meta().v);
}

void elementF() {
  final d = Dir();
  d.add('a', File());
  d.open('a')!.meta().v = source();
  sink(d.open('a')!.meta().v);
}

void elementC() {
  final d = Dir(), other = Dir();
  d.add('a', File());
  other.add('a', File());
  d.open('a')!.meta().v = source();
  sink(other.open('a')!.meta().v);
}

void inheritedF() {
  final n = pickBase(1);
  n.meta().v = source();
  sink(n.meta().v);
}

void inheritedC() {
  final n = pickBase(1), o = pickBase(2);
  n.meta().v = source();
  sink(o.meta().v);
}

void getterF() {
  final n = pickGot(1);
  n.meta.v = source();
  sink(n.meta.v);
}

void getterC() {
  final n = pickGot(1), o = pickGot(2);
  n.meta.v = source();
  sink(o.meta.v);
}
