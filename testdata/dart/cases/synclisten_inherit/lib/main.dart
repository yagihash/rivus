import 'dart:async';

void handle(int v) {}

// The controller is stored by a subclass in a field that its base class declares (not final): the listen and the add of the
// base meet the stores of the subclass, so the field is one, whichever class the receiver of a store is typed as.

// every store is a sync controller, and it is in the subclass: the add calls the callback
class BaseA {
  StreamController<int>? dl;

  void start() {
    dl!.stream.listen((v) {
      handle(v);
    });
  }

  void put(int x) {
    dl!.add(x);
  }
}

class SubA extends BaseA {
  void init() {
    dl = StreamController<int>(sync: true);
  }
}

// the subclass stores a controller that is not sync: the edge stays at the listen
class BaseB {
  StreamController<int>? dl;

  void start() {
    dl!.stream.listen((v) {
      handle(v);
    });
  }

  void put(int x) {
    dl!.add(x);
  }

  void init() {
    dl = StreamController<int>(sync: true);
  }
}

class SubB extends BaseB {
  void slow() {
    dl = StreamController<int>();
  }
}

// the base stores a controller that is not sync and the subclass a sync one: the edge stays at the listen
class BaseC {
  StreamController<int>? dl;

  void start() {
    dl!.stream.listen((v) {
      handle(v);
    });
  }

  void put(int x) {
    dl!.add(x);
  }

  void init() {
    dl = StreamController<int>();
  }
}

class SubC extends BaseC {
  void fast() {
    dl = StreamController<int>(sync: true);
  }
}

// the listen is in the subclass, the add in the base, every store sync: the add calls the callback
class BaseD {
  StreamController<int>? dl;

  void put(int x) {
    dl!.add(x);
  }

  void init() {
    dl = StreamController<int>(sync: true);
  }
}

class SubD extends BaseD {
  void start() {
    dl!.stream.listen((v) {
      handle(v);
    });
  }
}

void useAll(int x) {
  SubA()
    ..init()
    ..start()
    ..put(x);
  SubB()
    ..init()
    ..start()
    ..put(x)
    ..slow();
  SubC()
    ..init()
    ..start()
    ..put(x)
    ..fast();
  SubD()
    ..init()
    ..start()
    ..put(x);
}
