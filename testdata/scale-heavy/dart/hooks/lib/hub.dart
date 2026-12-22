import 'bench.dart';
import 'parts.dart';
import 'stir.dart';

class Hub {
  final List<void Function(int)> fs = [];

  void add(void Function(int) f) {
    fs.add(f);
  }

  void fire(int i, int x) {
    fs[i](x);
  }

  void swap(int a, int b) {
    final f = fs[a];
    fs[a] = fs[b];
    fs[b] = f;
  }

  void all(int x) {
    for (final f in fs) {
      f(x);
    }
  }
}

void drive() {
  final h = Hub();
  final vals = List<int>.filled(12, 0);
  final objs = List<Object?>.filled(12, null);
  load0(vals);
  build0(h, objs);
  final x = source(13);
  stir0(h, x);
  for (var m = 0; 3 * m + 1 < 12; m += 2) {
    h.swap(3 * m, 3 * m + 1);
  }
  for (var i = 2; i < 12; i += 3) {
    h.fire(i, vals[i]);
  }
  h.all(source(12));
  for (var i = 0; i < 12; i++) {
    if (i % 3 != 2) {
      h.fire(i, vals[i]);
    }
  }
  check0(objs);
}

class s_Hub {
  final List<void Function(String)> fs = [];

  void add(void Function(String) f) {
    fs.add(f);
  }

  void fire(int i, String x) {
    fs[i](x);
  }

  void swap(int a, int b) {
    final f = fs[a];
    fs[a] = fs[b];
    fs[b] = f;
  }

  void all(String x) {
    for (final f in fs) {
      f(x);
    }
  }
}

void s_drive() {
  final h = s_Hub();
  final vals = List<String>.filled(12, '');
  final objs = List<Object?>.filled(12, null);
  s_load0(vals);
  s_build0(h, objs);
  final x = sourceString(13);
  s_stir0(h, x);
  for (var m = 0; 3 * m + 1 < 12; m += 2) {
    h.swap(3 * m, 3 * m + 1);
  }
  for (var i = 2; i < 12; i += 3) {
    h.fire(i, vals[i]);
  }
  h.all(sourceString(12));
  for (var i = 0; i < 12; i++) {
    if (i % 3 != 2) {
      h.fire(i, vals[i]);
    }
  }
  s_check0(objs);
}
