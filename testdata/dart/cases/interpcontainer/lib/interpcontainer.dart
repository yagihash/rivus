// A value put into a string is in the string as a whole: a function that takes the string apart (`split`) still has it.
// A function that ends in F has a finding, one that ends in C has none.
import 'lib.dart';

class Box {
  Box(this.f);
  final String f;
  @override
  String toString() => 'Box($f)';
}

String _part(String s) => s.split('!')[1];

void listF() {
  sink(_part('${[source()]}'));
}

void mapF() {
  sink(_part('${{'a': source()}}'));
}

void setF() {
  sink(_part('${{source()}}'));
}

void recordF() {
  sink(_part('${(a: source(), b: 1)}'));
}

void objectF() {
  // typed Object: what its toString prints is not said at the interpolation
  final Object o = Box(source());
  sink(_part('$o'));
}

void nestedF() {
  sink(_part('${[
    {'a': [source()]}
  ]}'));
}

void objectTypedF() {
  final Object o = [source()];
  sink(_part('$o'));
}

void dynamicF() {
  final dynamic d = [source()];
  sink(_part('$d'));
}

String _show(Object o) => '$o';

void helperF() {
  sink(_part(_show([source()])));
}

void otherVarC() {
  final used = [source()];
  final other = ['a!b'];
  sink(_part('$other'));
  used.clear();
}

void constListC() {
  source();
  sink(_part('${['a!b']}'));
}

class Two {
  Two(this.v, this.w);
  final String v;
  final String w;
  @override
  String toString() => v;
}

class Plain {
  Plain(this.f);
  final String f;
}

void unprintedFieldC() {
  sink(_part('${Two('a!b', source())}'));
}

void noToStringC() {
  sink(_part('${Plain(source())}'));
}

void numberC() {
  final n = source().length;
  sink(_part('$n'));
}
