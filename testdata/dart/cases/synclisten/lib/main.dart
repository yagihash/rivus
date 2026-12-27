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

// ---- step 3: a controller held in a field, the listen and the add in other methods ----

class Holder {
  final StreamController<int> dl = StreamController<int>(sync: true);

  void start() {
    dl.stream.listen((v) {
      handle(v);
    });
  }

  void put(int x) {
    dl.add(x);
  }
}

class CtorHolder {
  final StreamController<int> dl;

  CtorHolder() : dl = StreamController<int>(sync: true) {
    dl.stream.listen((v) {
      handle(v);
    });
  }

  void put(int x) {
    dl.add(x);
  }
}

// the field is made sync by one constructor and by default in the other
class Mixed {
  final StreamController<int> dl;

  Mixed.fast() : dl = StreamController<int>(sync: true);
  Mixed.slow() : dl = StreamController<int>();

  void start() {
    dl.stream.listen((v) {
      handle(v);
    });
  }

  void put(int x) {
    dl.add(x);
  }
}

class SlowHolder {
  final StreamController<int> dl = StreamController<int>();

  void start() {
    dl.stream.listen((v) {
      handle(v);
    });
  }

  void put(int x) {
    dl.add(x);
  }
}

// the controller is given from outside: not read
class GivenHolder {
  final StreamController<int> dl;
  GivenHolder(this.dl);

  void start() {
    dl.stream.listen((v) {
      handle(v);
    });
  }

  void put(int x) {
    dl.add(x);
  }
}

void fieldSyncF(int x) {
  final h = Holder();
  h.start();
  h.put(x);
}

// ---- the handler of the subscription is replaced: not read, the edge stays at the listen ----

void onDataC(int x) {
  final c = StreamController<int>(sync: true);
  final sub = c.stream.listen((v) {
    handle(v);
  });
  sub.onData((v) {});
  c.add(x);
}

// the new handler is what the add runs: onData has a model row of calls, so the graph has an edge from the call of onData to the
// handler (the add has none), and the handler's own call of handle is in the graph

void onDataNewC(int x) {
  final c = StreamController<int>(sync: true);
  final sub = c.stream.listen((v) {});
  sub.onData((v) {
    handle(v);
  });
  c.add(x);
}

// ---- cancel is not looked at: the add calls the callback (a cancel after the adds is the usual one) ----

void cancelF(int x) {
  final c = StreamController<int>(sync: true);
  final sub = c.stream.listen((v) {
    handle(v);
  });
  c.add(x);
  sub.cancel();
}

// ---- the field key is made of the family of classes: two subclasses of one base share a field name ----

class SharedBase {
  StreamController<int>? dl;
}

// a sync controller in the field, with its listen and its add
class SharedSync extends SharedBase {
  void init() {
    dl = StreamController<int>(sync: true);
  }

  void start() {
    dl!.stream.listen((v) {
      handle(v);
    });
  }

  void put(int x) {
    dl!.add(x);
  }
}

// the field of the same name holds a controller that is not sync. It is another object's field, but the key
// is shared (the family is the same), so the add of SharedSync does not move the edge
class SharedSlow extends SharedBase {
  void init() {
    dl = StreamController<int>();
  }
}

// ---- the edges of one add are limited to four listeners ----

void fourListenersF(int x) {
  final c = StreamController<int>(sync: true);
  c.stream.listen((v) {
    handle(v);
  });
  c.stream.listen((v) {
    handle(v);
  });
  c.stream.listen((v) {
    handle(v);
  });
  c.stream.listen((v) {
    handle(v);
  });
  c.add(x);
}

void fiveListenersF(int x) {
  final c = StreamController<int>(sync: true);
  c.stream.listen((v) {
    handle(v);
  });
  c.stream.listen((v) {
    handle(v);
  });
  c.stream.listen((v) {
    handle(v);
  });
  c.stream.listen((v) {
    handle(v);
  });
  c.stream.listen((v) {
    handle(v);
  });
  c.add(x);
}
