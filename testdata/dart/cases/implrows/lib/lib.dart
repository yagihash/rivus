// Every case calls a method through an abstract class and hands what comes back to sink under the name of the case.
String source() => '';
void sink(String tag, String s) {}
void sinkOne(String s) {}

abstract class Flower {
  String flow(String s);
}

class FlowImpl extends Flower {
  String flow(String s) => s;
}

abstract class Purer {
  String pure(String s);
}

class PureImpl extends Purer {
  String pure(String s) => s;
}

abstract class Box {
  void put(String s);
  String get();
}

class BoxImpl extends Box {
  String v = '';
  void put(String s) {
    v = s;
  }

  String get() => v;
}

abstract class Mixed {
  String mixed(String s);
}

class MixedRow extends Mixed {
  String mixed(String s) => '';
}

class MixedRead extends Mixed {
  String mixed(String s) => s;
}

abstract class Half {
  String half(String s);
}

class HalfRow extends Half {
  String half(String s) => '';
}

class HalfBare extends Half {
  String half(String s) => '';
}

abstract class Sinker {
  void drop(String s);
}

class SinkImpl extends Sinker {
  void drop(String s) {}
}

abstract class Runner {
  void run(String s, void Function(String) f);
}

class RunImpl extends Runner {
  void run(String s, void Function(String) f) {}
}

abstract class Reader {
  String read();
}

class ReadImpl extends Reader {
  String read() => '';
}

// The functions are given by name: the row of calls of the implementation says whether they are called.
abstract class Quiet {
  void quiet(String s, void Function(String) f);
}

class QuietImpl extends Quiet {
  void quiet(String s, void Function(String) f) {}
}

void quietNamed(Quiet c) => c.quiet(source(), sinkOne);
void runNamed(Runner c) => c.run(source(), sinkOne);

void flows(Flower c) => sink('flows', c.flow(source()));
void pure(Purer c) => sink('pure', c.pure(source()));
void put(Box c) {
  c.put(source());
  sink('put', c.get());
}

void mixed(Mixed c) => sink('mixed', c.mixed(source()));
void half(Half c) => sink('half', c.half(source()));
void drop(Sinker c) => c.drop(source());
void run(Runner c) => c.run(source(), (x) => sink('calls', x));
void read(Reader c) => sink('source', c.read());
void tearOff(Flower c) {
  final f = c.flow;
  sink('tear-off', f(source()));
}

void main() {
  flows(FlowImpl());
  pure(PureImpl());
  put(BoxImpl());
  mixed(MixedRow());
  mixed(MixedRead());
  half(HalfRow());
  half(HalfBare());
  drop(SinkImpl());
  run(RunImpl());
  read(ReadImpl());
  tearOff(FlowImpl());
  quietNamed(QuietImpl());
  runNamed(RunImpl());
}
