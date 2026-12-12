import 'dart:async';

void handle(int v) {}

// ---- a pause that is not tied to its listen: the edge stays moved to the add, which is more than what runs (the over side).
// The subscription goes through a phi, a field or another function, so which controller it belongs to is not known. ----

void phiPauseF(int x, bool flag) {
  final c = StreamController<int>(sync: true);
  final sub = c.stream.listen((v) {
    handle(v);
  });
  final other = StreamController<int>().stream.listen((v) {});
  final picked = flag ? sub : other;
  picked.pause();
  c.add(x);
}

void pauseIt(StreamSubscription<int> s) {
  s.pause();
}

void otherFnPauseF(int x) {
  final c = StreamController<int>(sync: true);
  final sub = c.stream.listen((v) {
    handle(v);
  });
  pauseIt(sub);
  c.add(x);
}

class SubKeeper {
  StreamSubscription<int>? kept;

  void pauseKept() {
    kept?.pause();
  }
}

void fieldPauseF(int x) {
  final k = SubKeeper();
  final c = StreamController<int>(sync: true);
  k.kept = c.stream.listen((v) {
    handle(v);
  });
  k.pauseKept();
  c.add(x);
}
