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

// the shape of a program: the stream is kept in a variable, the subscription is used, and the controller is copied to a variable
class Writer {
  final StreamController<String> dl = StreamController<String>(sync: true);
  late final Future<void> written;

  Writer() {
    final Stream<String> lines = dl.stream;
    final StreamSubscription<String> sub = lines.listen(writeDead);
    written = sub.asFuture<void>();
  }

  void writeDead(String line) {
    sink(line);
  }

  void deadLetter(String s) {
    final StreamController<String> ctl = dl;
    ctl.add('x|$s');
  }
}

void copiedF() {
  Writer().deadLetter(source());
}

class VCopy {
  final StreamController<String> dl = StreamController<String>();
  late final Future<void> written;

  VCopy() {
    dl.stream.listen(w);
  }

  void w(String line) {
    sink(line);
  }

  void put(String s) {
    final StreamController<String> ctl = dl;
    ctl.add(s);
  }
}

void vVCopyF() {
  VCopy().put(source());
}

class VLines {
  final StreamController<String> dl = StreamController<String>();
  late final Future<void> written;

  VLines() {
    final Stream<String> lines = dl.stream;
    lines.listen(w);
  }

  void w(String line) {
    sink(line);
  }

  void put(String s) {
    dl.add(s);
  }
}

void vVLinesF() {
  VLines().put(source());
}

class VSub {
  final StreamController<String> dl = StreamController<String>();
  late final Future<void> written;

  VSub() {
    final sub = dl.stream.listen(w);
    written = sub.asFuture<void>();
  }

  void w(String line) {
    sink(line);
  }

  void put(String s) {
    dl.add(s);
  }
}

void vVSubF() {
  VSub().put(source());
}

class VInterp {
  final StreamController<String> dl = StreamController<String>();
  late final Future<void> written;

  VInterp() {
    dl.stream.listen(w);
  }

  void w(String line) {
    sink(line);
  }

  void put(String s) {
    dl.add('x|$s');
  }
}

void vVInterpF() {
  VInterp().put(source());
}

// a Completer held in a field, as the controller is: the value it is completed with reaches the callback of `future.then` when the
// future is read after the `complete`
class Waiter {
  final Completer<String> done = Completer<String>();

  void run(String s) {
    done.complete(s);
    done.future.then((v) => sink(v));
  }
}

void completerF() {
  Waiter().run(source());
}

class WaiterC {
  final Completer<String> done = Completer<String>();

  void run(String s) {
    done.complete(s);
    done.future.then((v) => sink(''));
  }
}

void completerC() {
  WaiterC().run(source());
}

// the `complete` and the `future.then` are in different methods, the `complete` first: the value reaches the callback
class Split {
  final Completer<String> done = Completer<String>();

  void put(String s) {
    done.complete(s);
  }

  void listen() {
    done.future.then((v) => sink(v));
  }

  void both(String s) {
    put(s);
    listen();
  }
}

void completerSplitF() {
  Split().both(source());
}

// the same shape, the callback sinks a constant
class SplitC {
  final Completer<String> done = Completer<String>();

  void put(String s) {
    done.complete(s);
  }

  void listen() {
    done.future.then((v) => sink(''));
  }

  void both(String s) {
    put(s);
    listen();
  }
}

void completerSplitC() {
  SplitC().both(source());
}

// KNOWN MISSES: `Completer.future` and `StreamController.sink` are a flow from the receiver to the result, not an alias (as
// `StreamController.stream` is), so what is written to the controller after the read is not seen through it. They are kept so:
// a case that ends in C here has no finding today, and gains one the day the alias is added (remove this note then).
class FutureFirst {
  final Completer<String> done = Completer<String>();

  FutureFirst() {
    done.future.then((v) => sink(v));
  }

  void put(String s) {
    done.complete(s);
  }
}

void futureFirstKnownMissC() {
  FutureFirst().put(source());
}

class ViaSink {
  final StreamController<String> dl = StreamController<String>();

  ViaSink() {
    dl.stream.listen((v) => sink(v));
  }

  void put(String s) {
    dl.sink.add(s);
  }
}

void sinkAddKnownMissC() {
  ViaSink().put(source());
}
