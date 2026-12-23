// A dependency that makes closures which capture objects holding closures, and calls them in recursive methods: the
// shape of the decoders of package:archive. Carrying what these closures captured does not come to an end.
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

// Closures that the dependency makes itself: what they captured is not carried.
String ranHere(String v) => run(() => v);
String Function() made(String v) => () => v;

class Lazy {
  Lazy(String v) : get = (() => v);
  final String Function() get;
}
