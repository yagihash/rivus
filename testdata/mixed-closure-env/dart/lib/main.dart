import 'dart:io';

class O {
  String v = '';
}

String src() => Platform.environment['X']!;
void sink(String s) {
  Process.run(s, []);
}

void indexed() {
  final o = O();
  final l = <O>[O()];
  l[0] = o;
  l[0].v = src();
  sink(o.v);
}

void mapped() {
  final o = O();
  final m = <String, O>{};
  m['k'] = o;
  m['k']!.v = src();
  sink(o.v);
}

void added() {
  final o = O();
  final l = <O>[];
  l.add(o);
  l[0].v = src();
  sink(o.v);
}

void literal() {
  final o = O();
  final l = [o];
  l[0].v = src();
  sink(o.v);
}

void put(Map<String, O> m, O o) {
  m['k'] = o;
}

void calleePut() {
  final o = O();
  final m = <String, O>{};
  put(m, o);
  m['k']!.v = src();
  sink(o.v);
}

void apply(void Function(String) f, String s) {
  f(s);
}

void applied() {
  final o = O();
  apply((s) {
    o.v = s;
  }, src());
  sink(o.v);
}

void main() {
  indexed();
  mapped();
  added();
  literal();
  calleePut();
  applied();
}
