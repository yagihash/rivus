// A dependency that makes closures which capture objects holding closures, and calls them in recursive methods: the
// shape of the decoders of package:archive. Carrying all that these closures captured does not come to an end.
import 'dart:async';

bool guard(bool Function() f) => f();

abstract class Node {
  Object? data;
  Node? next;
  bool Function()? later;
  Object? read(Node other);
}

class Node0 extends Node {
  @override
  Object? read(Node other) {
    var held = data;
    final rest = next;
    guard(() {
      held = other.read(this);
      next = other;
      return rest != null;
    });
    later = () {
      other.data = held;
      data = rest;
      return guard(() => other.read(Node1()) != held);
    };
    other.later = later;
    return held;
  }
}

class Node1 extends Node {
  @override
  Object? read(Node other) {
    var held = data;
    final rest = next;
    guard(() {
      held = other.read(this);
      next = other;
      return rest != null;
    });
    later = () {
      other.data = held;
      data = rest;
      return guard(() => other.read(Node0()) != held);
    };
    other.later = later;
    return held;
  }
}

Object? decode(Object? input) {
  Node n = Node0()..data = input;
  n = Node1()
    ..next = n
    ..data = input;
  return n.read(n);
}

// Calls a callback of the caller and returns its result.
T run<T>(T Function() f) => f();

// Closures that the dependency makes and only passes to a call: they carry the functions they captured and the
// parameters of the function that makes them.
String ranHere(String v) => run(() => v);
T wrap<T>(T Function() f) => run(() => f());
T wrapTwice<T>(T Function() f) => run(() => run(() => f()));
T zoned<T>(T Function() f) => runZoned(() => f());
T tried<T>(T Function() f) {
  try {
    return run(() => f());
  } finally {
    guard(() => true);
  }
}

String applied(String Function(String) f, String v) => run(() => f(v));
// The same shape for the control: the callbacks that one function is given are not told apart by caller.
String appliedOther(String Function(String) f, String v) => run(() => f(v));

// Closures that the dependency returns or stores: what they captured is not carried.
String Function() made(String v) => () => v;

class Lazy {
  Lazy(String v) : get = (() => v);
  final String Function() get;
}

// Recursive methods that wrap the callback they pass on. A closure made in a recursion carries nothing: carried, the
// callback would be wrapped once more on every turn, and the work grew exponentially with the number of classes.
abstract class Relay {
  Object? pass(Relay other, Object? Function() k);
}

class Relay0 extends Relay {
  @override
  Object? pass(Relay other, Object? Function() k) => other.pass(this, () => run(() => k()));
}

class Relay1 extends Relay {
  @override
  Object? pass(Relay other, Object? Function() k) => other.pass(this, () => run(() => k()));
}

class Relay2 extends Relay {
  @override
  Object? pass(Relay other, Object? Function() k) => other.pass(this, () => run(() => k()));
}

class Relay3 extends Relay {
  @override
  Object? pass(Relay other, Object? Function() k) => other.pass(this, () => run(() => k()));
}

class Relay4 extends Relay {
  @override
  Object? pass(Relay other, Object? Function() k) => other.pass(this, () => run(() => k()));
}

class Relay5 extends Relay {
  @override
  Object? pass(Relay other, Object? Function() k) => other.pass(this, () => run(() => k()));
}

class Relay6 extends Relay {
  @override
  Object? pass(Relay other, Object? Function() k) => other.pass(this, () => run(() => k()));
}

class Relay7 extends Relay {
  @override
  Object? pass(Relay other, Object? Function() k) => other.pass(this, () => run(() => k()));
}

class Relay8 extends Relay {
  @override
  Object? pass(Relay other, Object? Function() k) => other.pass(this, () => run(() => k()));
}

class Relay9 extends Relay {
  @override
  Object? pass(Relay other, Object? Function() k) => other.pass(this, () => run(() => k()));
}

class LastRelay extends Relay {
  @override
  Object? pass(Relay other, Object? Function() k) => k();
}

Object? relayed(Object? input) => Relay0().pass(LastRelay(), () => input);
