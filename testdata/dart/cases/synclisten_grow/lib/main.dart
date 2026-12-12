import 'dart:async';

void handle(int v) {}

// What a receiver refers to is found while the analysis runs, and a callee that is analysed later can add a controller to it.
// What was recorded before must not make the edge move when the final answer is more than one controller, or one that is made
// in another function.

StreamController<int> same(StreamController<int> a) => a;

StreamController<int> pick(bool f, StreamController<int> a) => f ? a : StreamController<int>();

// d is the sync controller, or what `same` returns of a default one: the edge stays at the listen
void growF(int x, bool flag) {
  final c1 = StreamController<int>(sync: true);
  final c2 = StreamController<int>();
  var d = c1;
  if (flag) d = same(c2);
  d.stream.listen((v) {
    handle(v);
  });
  d.add(x);
}

// d is the sync controller, or one that another function makes: the edge stays at the listen
void foreignF(int x, bool flag) {
  final c = StreamController<int>(sync: true);
  final d = pick(flag, c);
  d.stream.listen((v) {
    handle(v);
  });
  d.add(x);
}

// growF and cycleF call each other, so the controller that cycleF returns is not known when growF is first analysed: d is the
// sync controller alone at first, and the default one later. The edge stays at the listen.
void cycleF(int x, bool flag, int n) {
  final c1 = StreamController<int>(sync: true);
  final c2 = StreamController<int>();
  var d = c1;
  if (flag) d = relay(c2, x, n);
  d.stream.listen((v) {
    handle(v);
  });
  d.add(x);
}

StreamController<int> relay(StreamController<int> p, int x, int n) {
  if (n > 0) cycleF(x, true, n - 1);
  return p;
}
