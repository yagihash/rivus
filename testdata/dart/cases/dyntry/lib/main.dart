// Every expression that is lowered to more than one call (or a call and a copy) is used in a try, where the block of a call that may
// throw must end with that call.
class A {
  Object? m() => this;
  Object? get g => this;
  set s(Object? v) {}
  Object? operator +(Object? o) => o;
  Object? operator [](Object? i) => this;
  void operator []=(Object? i, Object? v) {}
  Object? call() => this;
}

typedef Fn = Object? Function(Object?);

Object? method(dynamic d) {
  try {
    return d.m();
  } catch (e) {
    rethrow;
  }
}

Object? methodArgs(dynamic d, Object? x) {
  try {
    return d.m(x, k: x);
  } catch (e) {
    rethrow;
  }
}

Object? getter(dynamic d) {
  try {
    return d.g;
  } catch (e) {
    rethrow;
  }
}

void setter(dynamic d, Object? v) {
  try {
    d.s = v;
    d.s += v;
  } catch (e) {
    rethrow;
  }
}

Object? operatorOf(dynamic d, Object? v) {
  try {
    return d + v;
  } catch (e) {
    rethrow;
  }
}

Object? index(dynamic d, Object? v) {
  try {
    d[v] = v;
    d[v] += v;
    return d[v];
  } catch (e) {
    rethrow;
  }
}

Object? callValue(dynamic f, Object? v) {
  try {
    return f(v);
  } catch (e) {
    rethrow;
  }
}

Object? callValueTyped(Fn f, Object? v) {
  try {
    return f(v) ?? f.call(v);
  } catch (e) {
    rethrow;
  }
}

Object? nullAware(dynamic d, A? a) {
  try {
    return d?.m() ?? a?.m() ?? a?.g ?? d?.g;
  } catch (e) {
    rethrow;
  }
}

Object? cascade(dynamic d) {
  try {
    return d..m()..g;
  } catch (e) {
    rethrow;
  }
}

Object? removeLast(List<A> xs) {
  try {
    return xs.removeLast();
  } catch (e) {
    rethrow;
  }
}

Object? removeLastFinally(List<A> xs) {
  try {
    return xs.removeAt(0);
  } finally {
    print(1);
  }
}

Object? spreads(Map<String, A> m, List<Fn> l) {
  try {
    return [...l, ...m.keys, {...m}];
  } catch (e) {
    rethrow;
  }
}

Object? interpolated(dynamic d) {
  try {
    return '${d.m()} ${d.g}';
  } catch (e) {
    rethrow;
  }
}

Object? nested(dynamic d) {
  try {
    try {
      return d.m().m();
    } finally {
      print(2);
    }
  } on Object {
    return null;
  }
}

Stream<Object?> gen(dynamic d, Iterable<Object?> it) async* {
  try {
    yield* d.m();
    for (final x in it) {
      yield x;
    }
    await for (final x in d.g) {
      yield x;
    }
  } catch (e) {
    rethrow;
  }
}

void main() {
  final a = A();
  print(method(a));
  print(methodArgs(a, 1));
  print(getter(a));
  setter(a, 1);
  print(operatorOf(a, 1));
  print(index(a, 1));
  print(callValue((x) => x, 1));
  print(callValueTyped((x) => x, 1));
  print(nullAware(a, a));
  print(cascade(a));
  print(removeLast([a]));
  print(removeLastFinally([a]));
  print(spreads({'a': a}, []));
  print(interpolated(a));
  print(nested(a));
}
