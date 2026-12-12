// A StreamController held in a field and listened to by a callback: a value added to the controller reaches the callback, whether the
// listener is a method reference or a lambda, and whether it is set up in the constructor or in a method. A function whose name ends in
// F has a flow; one that ends in C has none.
import 'dart:async';

String source() => 'tainted';
void sink(String s) {}

class Dead {
  final StreamController<String> dl = StreamController<String>();

  Dead() {
    dl.stream.listen(write);
  }

  void write(String s) {
    sink(s);
  }

  void put(String s) {
    dl.add(s);
  }
}

class Lam {
  final StreamController<String> dl = StreamController<String>();

  void start() {
    dl.stream.listen((s) {
      sink(s);
    });
  }

  void put(String s) {
    dl.add(s);
  }
}

class Quiet {
  final StreamController<String> dl = StreamController<String>();

  Quiet() {
    dl.stream.listen(write);
  }

  void write(String s) {
    sink('');
  }

  void put(String s) {
    dl.add(s);
  }
}

void ctorMethodRefF() {
  Dead().put(source());
}

void lambdaF() {
  final l = Lam();
  l.start();
  l.put(source());
}

void ctorMethodRefC() {
  Quiet().put(source());
}

void localF() {
  final c = StreamController<String>();
  c.stream.listen((s) => sink(s));
  c.add(source());
}

class Same {
  final StreamController<String> dl = StreamController<String>();

  void run(String s) {
    dl.stream.listen((v) => sink(v));
    dl.add(s);
  }
}

void sameMethodF() {
  Same().run(source());
}

class AddFirst {
  final StreamController<String> dl = StreamController<String>();

  void run(String s) {
    dl.add(s);
    dl.stream.listen((v) => sink(v));
  }
}

void addFirstF() {
  AddFirst().run(source());
}

class Two {
  final StreamController<String> dl = StreamController<String>();

  void start() {
    dl.stream.listen((v) => sink(v));
  }

  void put(String s) {
    dl.add(s);
  }

  void both(String s) {
    start();
    put(s);
  }
}

void twoF() {
  Two().both(source());
}

class CtorLam {
  final StreamController<String> dl = StreamController<String>();

  CtorLam() {
    dl.stream.listen((v) => sink(v));
  }

  void put(String s) {
    dl.add(s);
  }
}

void ctorLamF() {
  CtorLam().put(source());
}

class MethRef {
  final StreamController<String> dl = StreamController<String>();

  void start() {
    dl.stream.listen(write);
  }

  void write(String s) {
    sink(s);
  }

  void put(String s) {
    dl.add(s);
  }
}

void methRefF() {
  final m = MethRef();
  m.start();
  m.put(source());
}

// the callback writes a constant: what is added is not what it sinks
class CtorLamC {
  final StreamController<String> dl = StreamController<String>();

  CtorLamC() {
    dl.stream.listen((v) => sink(''));
  }

  void put(String s) {
    dl.add(s);
  }
}

void ctorLamC() {
  CtorLamC().put(source());
}

class MethRefC {
  final StreamController<String> dl = StreamController<String>();

  void start() {
    dl.stream.listen(write);
  }

  void write(String s) {
    sink('');
  }

  void put(String s) {
    dl.add(s);
  }
}

void methRefC() {
  final m = MethRefC();
  m.start();
  m.put(source());
}
