// The type of an object that is made by a constructor, or by a function whose every return is one, decides which
// implementation a call through an interface reaches. Each sink has its own name, so that a finding says which one.
String source() => 'x';
void sink(String v) {}

abstract interface class Out {
  void w(String s);
}

class Disk implements Out {
  void w(String s) {
    sink(s);
  }
}

class Nop implements Out {
  void w(String s) {}
}

// A parameter as the receiver, one and two calls deep.
void put(Out o, String s) => o.w(s);
void outer(Out o, String s) => put(o, s);

void made() {
  put(Disk(), '-');
  put(Nop(), source());
}

void madeTwoDeep() {
  outer(Disk(), '-');
  outer(const Nop2(), source());
}

class Nop2 implements Out {
  const Nop2();
  void w(String s) {}
}

void reaches() {
  outer(Disk(), source());
}

// The receiver is the result of a function that makes one type, in the function that calls it.
abstract interface class Store {
  void add(String s);
  void replay();
}

class Db implements Store {
  var row = '';
  void add(String s) {
    row = s;
  }

  void replay() {
    sink(row);
  }
}

class Mem implements Store {
  var row = '';
  void add(String s) {
    row = s;
  }

  void replay() {
    sink(row);
  }
}

Store newDb() => Db();
Store newMem() => Mem();

void factories() {
  final a = newDb();
  a.add(source());
  a.replay();
  final b = newMem();
  b.add('-');
  b.replay();
}

// Where the type is not decided, or is a subclass of the one that was called, the flow stays.
class Base implements Out {
  Base();
  factory Base.loud() => Loud();
  factory Base.either(bool b) => b ? Loud() : Base();
  factory Base.quiet() = Quiet;
  void w(String s) {}
}

class Loud extends Base {
  void w(String s) {
    sink(s);
  }
}

class Quiet extends Base {
  void w(String s) {}
}

void factorySubclass() {
  put(Base.loud(), source());
}

void factoryEither() {
  put(Base.either(source() == ''), source());
}

// A redirecting factory is the constructor that it redirects to: Quiet does not reach Loud.
void factoryRedirect() {
  put(Base.quiet(), source());
}

Out pick(bool b) {
  if (b) return Disk();
  return Nop();
}

void twoReturns() {
  put(pick(source() == ''), source());
}

Out countdown(int n) {
  if (n > 0) return countdown(n - 1);
  return Disk();
}

void recursive() {
  put(countdown(1), source());
}

external Out elsewhere();

void bodyNotRead() {
  put(elsewhere(), source());
}

class Maker {
  Out make() => Nop();
}

class DiskMaker extends Maker {
  Out make() => Disk();
}

void overridden(Maker m) {
  put(m.make(), source());
}

// `this` in a constructor is the object of the subclass too.
class Hooked implements Out {
  Hooked() {
    put(this, source());
  }
  void w(String s) {}
}

class LoudHooked extends Hooked {
  void w(String s) {
    sink(s);
  }
}

class Called implements Out {
  Called() {
    this.w(source());
  }
  void w(String s) {}
}

class LoudCalled extends Called {
  void w(String s) {
    sink(s);
  }
}

// `super(...)` makes no object of the superclass: `this` after it may be of a subclass.
class Root implements Out {
  var made = 0;
  Root();
  void w(String s) {}
}

class Mid extends Root {
  Mid() : super() {
    put(this, source());
  }
}

class LoudMid extends Mid {
  void w(String s) {
    sink(s);
  }
}

// What an async function returns is what awaiting its call gives.
Future<Out> laterNop() async => Nop();
Future<Out> laterDisk() async => Disk();

Future<void> awaitedNop() async {
  put(await laterNop(), source());
}

Future<void> awaitedDisk() async {
  put(await laterDisk(), source());
}

void main() {
  LoudMid();
  overridden(DiskMaker());
  LoudHooked();
  LoudCalled();
}
