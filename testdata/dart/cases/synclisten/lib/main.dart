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

// ---- step 2: broadcast, more than one listener, a loop ----

void bcastSyncF(int x) {
  final c = StreamController<int>.broadcast(sync: true);
  c.stream.listen((v) {
    handle(v);
  });
  c.add(x);
}

void twoListenersF(int x) {
  final c = StreamController<int>.broadcast(sync: true);
  c.stream.listen((v) {
    handle(v);
  });
  c.stream.listen((v) {
    handle(v + 1);
  });
  c.add(x);
}

void inLoopF(int x) {
  final c = StreamController<int>(sync: true);
  for (var i = 0; i < 3; i++) {
    c.add(x);
    c.stream.listen((v) {
      handle(v);
    });
  }
}

// ---- step 2: as before ----

void bcastAddBeforeC(int x) {
  final c = StreamController<int>.broadcast(sync: true);
  c.add(x);
  c.stream.listen((v) {
    handle(v);
  });
}

void pauseC(int x) {
  final c = StreamController<int>(sync: true);
  final sub = c.stream.listen((v) {
    handle(v);
  });
  sub.pause();
  c.add(x);
}

void mapC(int x) {
  final c = StreamController<int>(sync: true);
  c.stream.map((v) => v + 1).listen((v) {
    handle(v);
  });
  c.add(x);
}

void sinkC(int x) {
  final c = StreamController<int>(sync: true);
  c.stream.listen((v) {
    handle(v);
  });
  c.sink.add(x);
}

void unknownClosureC(int x, List<void Function(int)> fs) {
  final c = StreamController<int>(sync: true);
  c.stream.listen(fs[0]);
  c.add(x);
}
