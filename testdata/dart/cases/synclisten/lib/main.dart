import 'dart:async';

void handle(int v) {}

// ---- edges at the add (sync: true, listen before add, one function) ----

void localSyncF(int x) {
  final c = StreamController<int>(sync: true);
  c.stream.listen((v) {
    handle(v);
  });
  c.add(x);
}

void copySyncF(int x) {
  final c = StreamController<int>(sync: true);
  final c2 = c;
  final s = c.stream;
  s.listen((v) {
    handle(v);
  });
  c2.add(x);
}

void lamRefF(int x) {
  final c = StreamController<int>(sync: true);
  c.stream.listen(handle);
  c.add(x);
}

// ---- as before: the edge stays at the listen, the add has none ----

void defaultC(int x) {
  final c = StreamController<int>();
  c.stream.listen((v) {
    handle(v);
  });
  c.add(x);
}

void syncFalseC(int x) {
  final c = StreamController<int>(sync: false);
  c.stream.listen((v) {
    handle(v);
  });
  c.add(x);
}

void syncVarC(int x, bool flag) {
  final c = StreamController<int>(sync: flag);
  c.stream.listen((v) {
    handle(v);
  });
  c.add(x);
}

void paramC(StreamController<int> c, int x) {
  c.stream.listen((v) {
    handle(v);
  });
  c.add(x);
}

void callbackC(int x) {
  final c = StreamController<int>(sync: true, onCancel: () {});
  c.stream.listen((v) {
    handle(v);
  });
  c.add(x);
}

void addBeforeC(int x) {
  final c = StreamController<int>(sync: true);
  c.add(x);
  c.stream.listen((v) {
    handle(v);
  });
}
