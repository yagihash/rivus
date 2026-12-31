// Reads and writes of a member of a `dynamic` value (`d.x`, `d.x = v`). The member is the field of that name, or a getter
// (setter) of that name in any class that is read: the receiver's class is not known, unless what was put in the local
// before it became `dynamic` says it (as for `d.m(x)`). A function whose name ends in F has a flow that is found, one that
// ends in C has none. Each case has member names of its own, since a name is all there is to go by.

String source() => 'tainted';
void sink(String s) {}

// a getter only
class OnlyGetter {
  final String _a;
  final String _b;
  OnlyGetter(this._a, this._b);
  String get only => _a;
  String get other => _b;
}

String readOnly(dynamic a) => a.only as String;
void getterF() {
  sink(readOnly(OnlyGetter(source(), 'k')));
}

String readOther(dynamic a) => a.other as String;
void getterC() {
  sink(readOther(OnlyGetter(source(), 'k')));
}

// one class has a field of the name, another a getter: both are read
class WithField {
  String both;
  WithField(this.both);
}

class WithGetter {
  final String _v;
  WithGetter(this._v);
  String get both => _v;
}

String readBothA(dynamic a) => a.both as String;
void bothFieldF() {
  sink(readBothA(WithField(source())));
}

String readBothB(dynamic a) => a.both as String;
void bothGetterF() {
  sink(readBothB(WithGetter(source())));
}

String readBothC(dynamic a) => a.both as String;
void bothNeitherC() {
  sink(readBothC(WithGetter('k')));
  sink(readBothC(WithField('k')));
}

// the value that a function returns is dynamic
class Returned {
  final String _v;
  Returned(this._v);
  String get returned => _v;
}

dynamic makeReturned(String v) => Returned(v);
void returnValueF() {
  sink(makeReturned(source()).returned as String);
}

class ReturnedC {
  final String _v;
  ReturnedC(this._v);
  String get returnedC => 'k';
}

dynamic makeReturnedC(String v) => ReturnedC(v);
void returnValueC() {
  sink(makeReturnedC(source()).returnedC as String);
}

// the value of a map is dynamic
class Held {
  final String _v;
  Held(this._v);
  String get held => _v;
}

void mapValueF() {
  final m = <String, dynamic>{'h': Held(source())};
  sink(m['h'].held as String);
}

class HeldC {
  final String _v;
  HeldC(this._v);
  String get heldC => 'k';
}

void mapValueC() {
  final m = <String, dynamic>{'h': HeldC(source())};
  sink(m['h'].heldC as String);
}

// a cascade reads and writes through the same receiver
class Cascaded {
  set cascaded(String v) {
    sink(v);
  }
}

void cascadeSetterF() {
  dynamic d = Cascaded();
  d..cascaded = source();
}

// `await d.x` of a getter that returns a future
class Later {
  final String _v;
  Later(this._v);
  Future<String> get later async => _v;
}

Future<void> awaitedF() async {
  dynamic d = Later(source());
  sink(await d.later as String);
}

// a setter
class Sinks {
  set into(String v) {
    sink(v);
  }
}

class Drops {
  set dropped(String v) {
    sink('constant');
  }
}

void setterF(dynamic d) {
  d.into = source();
}

void setterC(dynamic d) {
  d.dropped = source();
}

// what was in the local before it became dynamic narrows the accessors, as for a method: the getter of the other class
// is not called
class Quiet {
  String get pick => 'k';
  set put(String v) {}
}

class Loud {
  String get pick => source();
  set put(String v) {
    sink(v);
  }
}

void narrowedGetterC() {
  dynamic d = Quiet();
  sink(d.pick as String);
}

void narrowedSetterC() {
  dynamic d = Quiet();
  d.put = source();
}

// a getter of a class that the value may be is called when nothing says the class
void unknownGetterF(dynamic d) {
  sink(d.pick as String);
}
