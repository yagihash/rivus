// What the closures of a dependency drop. None of the flows of these functions is followed but those of viaHolderArg, passed
// and here: the project is told with capture_unbound where it gives them a value.

class Holder {
  final String Function(String) f;
  Holder(this.f);
  String run(String v) => f(v);
}

class Keeps {
  late final String Function() f;
  Keeps(String v) {
    f = () => v;
  }
  String run() => f();
}

class Stored {
  String Function(String) f = (v) => v;
  String run(String v) => f(v);
}

String nestedRead(String v) {
  var get = () => v;
  var outer = () => get();
  return outer();
}

String nestedLocal(String v) {
  var t = v;
  var get = () => t;
  var outer = () => get();
  return outer();
}

String nestedWrite(String v) {
  var x = '';
  var put = (String a) {
    x = a;
  };
  var outer = (String a) => put(a);
  outer(v);
  return x;
}

String viaKeeps(String v) => Keeps(v).run();

String viaHolder(String v) => Holder((a) => v).run('');

String viaStored(String v) {
  var o = Stored();
  o.f = (a) => v;
  return o.run('');
}

String viaHolderArg(String v) => Holder((a) => a).run(v);

String passed(String Function(String) f, String v) => f(v);

// the inner closure captures nothing, so nothing is dropped by the one that captures it
String nestedConst(String v) {
  var get = () => 'k';
  var outer = () => get();
  outer();
  return 'k';
}

// called where it is made: it is applied there
String here(String v) {
  var get = () => v;
  return get();
}
