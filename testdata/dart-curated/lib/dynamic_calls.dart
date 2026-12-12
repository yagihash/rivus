import 'lib.dart';

// A method of a `dynamic` value. The extractor does not know which class the receiver is of: the call has as
// candidates the methods of that name that take those arguments (`extractor/dart/lib/exprs.dart`,
// `_methodInvocation`). A name that no method has stays a call of `dart:core#dynamic.invoke`, which the model
// of dart-core.yaml covers (the receiver and the arguments go to the result).

class Loud {
  void shout(String s) {
    sink(s); // @sink(dyn-arg)
  }
}

// the method of the value takes the argument to a sink inside: the model has nothing about the body
void dynamic_arg() {
  final a = source(); // @source(dyn-arg)
  dynamic l = Loud();
  l.shout(a);
}

class Mute {
  String say(String s) => 'fixed';
}

// the method drops its argument: the model says the result is made of it
void dynamic_drop() {
  final c = source(); // @source(dyn-drop)
  dynamic m = Mute();
  final r = m.say(c);
  sink(r); // @sink(none)
  sink(c); // @sink(dyn-drop)
}

class Maker {
  String make() => source(); // @source(dyn-body)
}

// the method takes a source in its own body
void dynamic_body() {
  dynamic m = Maker();
  final r = m.make();
  sink(r); // @sink(dyn-body)
}

// a name that no method of the program has: the call is a `dart:core#dynamic.invoke`, and the model says the result is made of the arguments
void dynamic_unknown() {
  final c = source(); // @source(dyn-unknown)
  dynamic m = Mute();
  sink(m.noMethodOfThisName(c)); // @sink(dyn-unknown)
}
