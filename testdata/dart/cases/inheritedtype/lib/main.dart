// A class that only takes a method from a superclass or a mixin runs that one body: a call on an object made as it reaches no
// other override. Each function that makes a value from `source` is named after the case.
import 'dart:collection';

String source() => '';
void sink(String s) {}

abstract class Log {
  void w(String s);
}

// w of Nop keeps nothing, w of Quiet (which no object of these cases but a Quiet is) reaches the sink
class Nop implements Log {
  void w(String s) {}
}

class Quiet extends Nop {
  @override
  void w(String s) => sink(s);
}

class Silent extends Nop {}

// two levels, with an abstract class that declares it again in between
abstract class Again extends Silent {
  @override
  void w(String s);
}

class Deep extends Again {}

void run(Log l, String s) => l.w(s);

void inOne() {
  final Log l = Silent();
  l.w(source());
}

void across() => run(Silent(), source());

void acrossDeep() => run(Deep(), source());

void acrossReturned() => run(makeSilent(), source());

Log makeSilent() => Silent();

void acrossQuiet() => run(Quiet(), source());

// which of the two it is, is not known: both stay
void either(bool b) => run(b ? Silent() : Quiet(), source());

void unknown(Log l) => run(l, source());

// the inherited body is the one that reaches: it is kept, and the override that does not is not what runs
class Leak implements Log {
  void w(String s) => sink(s);
}

class Heir extends Leak {}

class Hush extends Leak {
  @override
  void w(String s) {}
}

void run2(Log l, String s) => l.w(s);

void heirReaches() => run2(Heir(), source());

void hushed() => run2(Hush(), source());

// a mixin's method comes before the superclass's, the last mixin first
mixin Loud on Nop {
  @override
  void w(String s) => sink(s);
}

mixin Mute on Nop {
  @override
  void w(String s) {}
}

class MuteThenLoud extends Nop with Mute, Loud {}

class LoudThenMute extends Nop with Loud, Mute {}

void run3(Log l, String s) => l.w(s);

void lastMixinReaches() => run3(MuteThenLoud(), source());

void lastMixinMute() => run3(LoudThenMute(), source());

// no body for the member: noSuchMethod answers, and nothing is said of what runs
class Any implements Log {
  @override
  noSuchMethod(Invocation i) => null;
}

void run4(Log l, String s) => l.w(s);

void answeredByNoSuchMethod() => run4(Any(), source());

class Loudest implements Log {
  void w(String s) => sink(s);
}

// a dynamic receiver
void dynamicHeir() {
  dynamic d = Silent();
  d.w(source());
}

// the method torn off an object of a class that inherits it
class Holder {
  final void Function(String) out;
  Holder(this.out);
  void get(String s) => out(s);
}

void boundHeir() => Holder(Silent().w).get(source());

void boundHeirReaches() {
  final f = Heir().w;
  f(source());
}

// the member a Bag runs is the SDK's, whose body is not read: not Shelf's, and nothing is said of it
class Shelf {
  void add(String s) {}
}

class Noisy extends Shelf {
  @override
  void add(String s) => sink(s);
}

class Bag extends Shelf with ListMixin<String> {
  final List<String> items = [];
  @override
  int get length => items.length;
  @override
  set length(int n) => items.length = n;
  @override
  String operator [](int i) => items[i];
  @override
  void operator []=(int i, String v) => items[i] = v;
}

void addTo(Shelf s, String v) => s.add(v);

void unreadMember() => addTo(Bag(), source());

// a private name of another library overrides nothing (other.dart)
class PrivateBase {
  void _w(String s) => sink(s);
  void go(String s) => _w(s);
}
