// A slot (an element, a field) read or written through a type that is wider or narrower than the one it was filled with
// keeps what is in it: a function whose name ends in F has a finding, one that ends in C has none.
// (cmd/rivus/dart_wideslot_test.go)
import 'lib.dart';

class Ba {
  String v;
  String note;
  Ba(this.v, this.note);
}

class It extends Ba {
  It(super.v, super.note);
}

class Wide {
  Map<String, dynamic> all;
  Wide(this.all);
}

class Held {
  Object x;
  Held(this.x);
}

Map<String, dynamic> copied(Map<String, It> m) => Map<String, It>.of(m);

void takenHit(Map<String, dynamic> m) {
  sink((m['a'] as It).v);
}

void takenField(Map<String, dynamic> m) {
  sink((m['a'] as It).note);
}

void takenClean(Map<String, dynamic> m) {
  sink((m['a'] as It).v);
}

T first<T>(List<T> l) => l[0];

void copyF() {
  final m = {'a': It(source(), 'x')};
  final Map<String, dynamic> o = Map<String, It>.of(m);
  sink((o['a'] as It).v);
}

void copyFieldC() {
  final m = {'a': It(source(), 'x')};
  final Map<String, dynamic> o = Map<String, It>.of(m);
  sink((o['a'] as It).note);
}

void copyCleanC() {
  final m = {'a': It('y', 'x')};
  final Map<String, dynamic> o = Map<String, It>.of(m);
  sink((o['a'] as It).v);
}

void plainF() {
  final m = {'a': It(source(), 'x')};
  final Map<String, dynamic> o = m;
  sink((o['a'] as It).v);
}

void plainFieldC() {
  final m = {'a': It(source(), 'x')};
  final Map<String, dynamic> o = m;
  sink((o['a'] as It).note);
}

void plainCleanC() {
  final m = {'a': It('y', 'x')};
  final Map<String, dynamic> o = m;
  sink((o['a'] as It).v);
}

void inferF() {
  final m = {'a': It(source(), 'x')};
  final Map<String, dynamic> o = Map.of(m);
  sink((o['a'] as It).v);
}

void inferCleanC() {
  final m = {'a': It('y', 'x')};
  final Map<String, dynamic> o = Map.of(m);
  sink((o['a'] as It).v);
}

void spreadF() {
  final m = {'a': It(source(), 'x')};
  final Map<String, dynamic> o = {...m};
  sink((o['a'] as It).v);
}

void spreadCleanC() {
  final m = {'a': It('y', 'x')};
  final Map<String, dynamic> o = {...m};
  sink((o['a'] as It).v);
}

void objectF() {
  final m = {'a': It(source(), 'x')};
  final Map<String, Object> o = Map<String, It>.from(m);
  sink((o['a'] as It).v);
}

void objectFieldC() {
  final m = {'a': It(source(), 'x')};
  final Map<String, Object> o = Map<String, It>.from(m);
  sink((o['a'] as It).note);
}

void objectCleanC() {
  final m = {'a': It('y', 'x')};
  final Map<String, Object> o = Map<String, It>.from(m);
  sink((o['a'] as It).v);
}

void listCopyF() {
  final l = [It(source(), 'x')];
  final List<dynamic> o = List<It>.of(l);
  sink((o[0] as It).v);
}

void listCopyFieldC() {
  final l = [It(source(), 'x')];
  final List<dynamic> o = List<It>.of(l);
  sink((o[0] as It).note);
}

void listCopyCleanC() {
  final l = [It('y', 'x')];
  final List<dynamic> o = List<It>.of(l);
  sink((o[0] as It).v);
}

void listPlainF() {
  final l = [It(source(), 'x')];
  final List<dynamic> o = l;
  sink((o[0] as It).v);
}

void listPlainFieldC() {
  final l = [It(source(), 'x')];
  final List<dynamic> o = l;
  sink((o[0] as It).note);
}

void listPlainCleanC() {
  final l = [It('y', 'x')];
  final List<dynamic> o = l;
  sink((o[0] as It).v);
}

void returnedF() {
  sink((copied({'a': It(source(), 'x')})['a'] as It).v);
}

void returnedFieldC() {
  sink((copied({'a': It(source(), 'x')})['a'] as It).note);
}

void returnedCleanC() {
  sink((copied({'a': It('y', 'x')})['a'] as It).v);
}

void valuesF() {
  final m = {'a': It(source(), 'x')};
  final Map<String, dynamic> o = m;
  for (final e in o.values) {
    sink((e as It).v);
  }
}

void valuesCleanC() {
  final m = {'a': It('y', 'x')};
  final Map<String, dynamic> o = m;
  for (final e in o.values) {
    sink((e as It).v);
  }
}

void baseF() {
  final m = {'a': It(source(), 'x')};
  final Map<String, Ba> o = m;
  sink(o['a']!.v);
}

void baseFieldC() {
  final m = {'a': It(source(), 'x')};
  final Map<String, Ba> o = m;
  sink(o['a']!.note);
}

void baseCleanC() {
  final m = {'a': It('y', 'x')};
  final Map<String, Ba> o = m;
  sink(o['a']!.v);
}

void paramF() {
  takenHit({'a': It(source(), 'x')});
}

void paramFieldC() {
  takenField({'a': It(source(), 'x')});
}

void paramCleanC() {
  takenClean({'a': It('y', 'x')});
}

void fieldF() {
  sink((Wide({'a': It(source(), 'x')}).all['a'] as It).v);
}

void fieldFieldC() {
  sink((Wide({'a': It(source(), 'x')}).all['a'] as It).note);
}

void fieldCleanC() {
  sink((Wide({'a': It('y', 'x')}).all['a'] as It).v);
}

void fieldObjectF() {
  sink((Held(It(source(), 'x')).x as It).v);
}

void fieldObjectFieldC() {
  sink((Held(It(source(), 'x')).x as It).note);
}

void fieldObjectCleanC() {
  sink((Held(It('y', 'x')).x as It).v);
}

void nullableF() {
  final l = [It(source(), 'x')];
  final List<Object?> o = l;
  sink((o[0] as It).v);
}

void nullableFieldC() {
  final l = [It(source(), 'x')];
  final List<Object?> o = l;
  sink((o[0] as It).note);
}

void nullableCleanC() {
  final l = [It('y', 'x')];
  final List<Object?> o = l;
  sink((o[0] as It).v);
}

void nestedF() {
  final m = {
    'a': [It(source(), 'x')],
  };
  final Map<String, List<dynamic>> o = m;
  sink((o['a']![0] as It).v);
}

void nestedFieldC() {
  final m = {
    'a': [It(source(), 'x')],
  };
  final Map<String, List<dynamic>> o = m;
  sink((o['a']![0] as It).note);
}

void nestedCleanC() {
  final m = {
    'a': [It('y', 'x')],
  };
  final Map<String, List<dynamic>> o = m;
  sink((o['a']![0] as It).v);
}

void nestedMapF() {
  final m = {
    'a': {'b': It(source(), 'x')},
  };
  final Map<String, dynamic> o = m;
  sink((o['a']['b'] as It).v);
}

void nestedMapFieldC() {
  final m = {
    'a': {'b': It(source(), 'x')},
  };
  final Map<String, dynamic> o = m;
  sink((o['a']['b'] as It).note);
}

void nestedMapCleanC() {
  final m = {
    'a': {'b': It('y', 'x')},
  };
  final Map<String, dynamic> o = m;
  sink((o['a']['b'] as It).v);
}

void setF() {
  final s = {It(source(), 'x')};
  final Set<dynamic> o = s;
  sink((o.first as It).v);
}

void setCleanC() {
  final s = {It('y', 'x')};
  final Set<dynamic> o = s;
  sink((o.first as It).v);
}

void forListF() {
  final l = [It(source(), 'x')];
  final List<dynamic> o = l;
  for (final e in o) {
    sink(e.v);
  }
}

void forListFieldC() {
  final l = [It(source(), 'x')];
  final List<dynamic> o = l;
  for (final e in o) {
    sink(e.note);
  }
}

void forListCleanC() {
  final l = [It('y', 'x')];
  final List<dynamic> o = l;
  for (final e in o) {
    sink(e.v);
  }
}

void recordF() {
  final r = (It(source(), 'x'), 1);
  final (Object, int) w = r;
  sink((w.$1 as It).v);
}

void recordFieldC() {
  final r = (It(source(), 'x'), 1);
  final (Object, int) w = r;
  sink((w.$1 as It).note);
}

void recordCleanC() {
  final r = (It('y', 'x'), 1);
  final (Object, int) w = r;
  sink((w.$1 as It).v);
}

void noCastF() {
  final m = {'a': It(source(), 'x')};
  final Map<String, dynamic> o = m;
  sink(o['a'].v);
}

void noCastFieldC() {
  final m = {'a': It(source(), 'x')};
  final Map<String, dynamic> o = m;
  sink(o['a'].note);
}

void noCastCleanC() {
  final m = {'a': It('y', 'x')};
  final Map<String, dynamic> o = m;
  sink(o['a'].v);
}

void patternF() {
  final m = {'a': It(source(), 'x')};
  final Map<String, dynamic> o = m;
  if (o['a'] case It y) sink(y.v);
}

void patternFieldC() {
  final m = {'a': It(source(), 'x')};
  final Map<String, dynamic> o = m;
  if (o['a'] case It y) sink(y.note);
}

void patternCleanC() {
  final m = {'a': It('y', 'x')};
  final Map<String, dynamic> o = m;
  if (o['a'] case It y) sink(y.v);
}

void genericF() {
  final l = [It(source(), 'x')];
  final List<dynamic> o = l;
  sink((first(o) as It).v);
}

void genericCleanC() {
  final l = [It('y', 'x')];
  final List<dynamic> o = l;
  sink((first(o) as It).v);
}

void capturedF() {
  final m = {'a': It(source(), 'x')};
  final Map<String, dynamic> o = m;
  final It y = o['a'] as It;
  final g = () => y.v;
  sink(g());
}

void capturedFieldC() {
  final m = {'a': It(source(), 'x')};
  final Map<String, dynamic> o = m;
  final It y = o['a'] as It;
  final g = () => y.note;
  sink(g());
}

void capturedCleanC() {
  final m = {'a': It('y', 'x')};
  final Map<String, dynamic> o = m;
  final It y = o['a'] as It;
  final g = () => y.v;
  sink(g());
}

void putDynamicF() {
  final m = <String, It>{};
  final Map<String, dynamic> o = m;
  final dynamic d = It(source(), 'x');
  o['a'] = d;
  sink(m['a']!.v);
}

void putDynamicFieldC() {
  final m = <String, It>{};
  final Map<String, dynamic> o = m;
  final dynamic d = It(source(), 'x');
  o['a'] = d;
  sink(m['a']!.note);
}

void putDynamicCleanC() {
  final m = <String, It>{};
  final Map<String, dynamic> o = m;
  final dynamic d = It('y', 'x');
  o['a'] = d;
  sink(m['a']!.v);
}

void asListF() {
  final dynamic d = It(source(), 'x');
  final List<dynamic> o = [d];
  sink((o as List<It>)[0].v);
}

void asListFieldC() {
  final dynamic d = It(source(), 'x');
  final List<dynamic> o = [d];
  sink((o as List<It>)[0].note);
}

void asListCleanC() {
  final dynamic d = It('y', 'x');
  final List<dynamic> o = [d];
  sink((o as List<It>)[0].v);
}

void writeCastF() {
  final m = {'a': It('k', 'x')};
  final Map<String, dynamic> o = m;
  (o['a'] as It).v = source();
  sink(m['a']!.v);
}

void writeCastFieldC() {
  final m = {'a': It('k', 'x')};
  final Map<String, dynamic> o = m;
  (o['a'] as It).note = source();
  sink(m['a']!.v);
}

void writeCastCleanC() {
  final m = {'a': It('k', 'x')};
  final Map<String, dynamic> o = m;
  (o['a'] as It).v = 'y';
  sink(m['a']!.v);
}

void writeDynamicF() {
  final m = {'a': It('k', 'x')};
  final Map<String, dynamic> o = m;
  o['a'].v = source();
  sink(m['a']!.v);
}

void writeDynamicFieldC() {
  final m = {'a': It('k', 'x')};
  final Map<String, dynamic> o = m;
  o['a'].note = source();
  sink(m['a']!.v);
}

void writeDynamicCleanC() {
  final m = {'a': It('k', 'x')};
  final Map<String, dynamic> o = m;
  o['a'].v = 'y';
  sink(m['a']!.v);
}

void writeNarrowF() {
  final m = {'a': It('k', 'x')};
  final Map<String, dynamic> o = m;
  m['a']!.v = source();
  sink((o['a'] as It).v);
}

void writeNarrowFieldC() {
  final m = {'a': It('k', 'x')};
  final Map<String, dynamic> o = m;
  m['a']!.note = source();
  sink((o['a'] as It).v);
}

void writeNarrowCleanC() {
  final m = {'a': It('k', 'x')};
  final Map<String, dynamic> o = m;
  m['a']!.v = 'y';
  sink((o['a'] as It).v);
}

void writeLoopF() {
  final l = [It('k', 'x')];
  final List<dynamic> o = l;
  for (final e in o) {
    e.v = source();
  }
  sink(l[0].v);
}

void writeLoopFieldC() {
  final l = [It('k', 'x')];
  final List<dynamic> o = l;
  for (final e in o) {
    e.note = source();
  }
  sink(l[0].v);
}

void writeLoopCleanC() {
  final l = [It('k', 'x')];
  final List<dynamic> o = l;
  for (final e in o) {
    e.v = 'y';
  }
  sink(l[0].v);
}

void writeVariableF() {
  final it = It('k', 'x');
  final Object d = it;
  (d as It).v = source();
  sink(it.v);
}

void writeVariableFieldC() {
  final it = It('k', 'x');
  final Object d = it;
  (d as It).note = source();
  sink(it.v);
}

void writeVariableCleanC() {
  final it = It('k', 'x');
  final Object d = it;
  (d as It).v = 'y';
  sink(it.v);
}

void writeFieldF() {
  final b = Held(It('k', 'x'));
  final It i = b.x as It;
  (b.x as It).v = source();
  sink(i.v);
}

void writeFieldFieldC() {
  final b = Held(It('k', 'x'));
  final It i = b.x as It;
  (b.x as It).note = source();
  sink(i.v);
}

void writeFieldCleanC() {
  final b = Held(It('k', 'x'));
  final It i = b.x as It;
  (b.x as It).v = 'y';
  sink(i.v);
}

void otherMapC() {
  final m = {'a': It(source(), 'x')};
  final n = {'a': It('y', 'x')};
  final Map<String, dynamic> o = n;
  sink((o['a'] as It).v);
  sink(m.length);
}

void otherKeyStringC() {
  final Map<String, dynamic> o = {'a': source(), 'b': It('k', 'x')};
  sink((o['b'] as It).v);
}

void otherWriteC() {
  final a = It('k', 'x');
  final b = It('k', 'x');
  final Object d = a;
  (d as It).v = source();
  sink(b.v);
}

void slotLaterC() {
  final b = Held('k');
  final Object x = b.x;
  b.x = source();
  sink(x as String);
}

dynamic topF;

void topLevelF() {
  topF = It(source(), 'x');
  sink((topF as It).v);
}

void captureWrittenF() {
  Object y = 1;
  final g = () {
    y = It(source(), 'x');
  };
  g();
  sink((y as It).v);
}

dynamic topFieldC;

void topLevelFieldC() {
  topFieldC = It(source(), 'x');
  sink((topFieldC as It).note);
}

void captureWrittenFieldC() {
  Object y = 1;
  final g = () {
    y = It(source(), 'x');
  };
  g();
  sink((y as It).note);
}

dynamic topCleanC;

void topLevelCleanC() {
  topCleanC = It('y', 'x');
  sink((topCleanC as It).v);
}

void captureWrittenCleanC() {
  Object y = 1;
  final g = () {
    y = It('y', 'x');
  };
  g();
  sink((y as It).v);
}

// a wide field read with no cast on the read itself
class Loose {
  dynamic x;
  Loose(this.x);
}

void looseReadF() {
  final d = Loose(0);
  d.x = It(source(), 'x');
  sink(d.x.v);
}

void looseReadFieldC() {
  final d = Loose(0);
  d.x = It(source(), 'x');
  sink(d.x.note);
}

void looseReadCleanC() {
  final d = Loose(0);
  d.x = It('y', 'x');
  sink(d.x.v);
}

void looseLocalF() {
  final d = Loose(0);
  d.x = It(source(), 'x');
  final dynamic q = d.x;
  sink((q as It).v);
}

void looseLocalFieldC() {
  final d = Loose(0);
  d.x = It(source(), 'x');
  final dynamic q = d.x;
  sink((q as It).note);
}

void looseLocalCleanC() {
  final d = Loose(0);
  d.x = It('y', 'x');
  final dynamic q = d.x;
  sink((q as It).v);
}

void promotedF() {
  final h = Held(0);
  h.x = It(source(), 'x');
  final q = h.x;
  if (q is It) sink(q.v);
}

void promotedFieldC() {
  final h = Held(0);
  h.x = It(source(), 'x');
  final q = h.x;
  if (q is It) sink(q.note);
}

void promotedCleanC() {
  final h = Held(0);
  h.x = It('y', 'x');
  final q = h.x;
  if (q is It) sink(q.v);
}

void looseListF() {
  final d = Loose(0);
  d.x = [source()];
  sink(d.x[0]);
}

void looseListCleanC() {
  final d = Loose(0);
  d.x = ['y'];
  sink(d.x[0]);
}

void looseMapF() {
  final d = Loose(0);
  d.x = {'a': source()};
  final dynamic q = d.x;
  sink(q['a']);
}

void looseMapCleanC() {
  final d = Loose(0);
  d.x = {'a': 'y'};
  final dynamic q = d.x;
  sink(q['a']);
}

void recordReadF() {
  final r = (It(source(), 'x'), 1);
  final (dynamic, int) w = r;
  sink(w.$1.v);
}

void recordReadFieldC() {
  final r = (It(source(), 'x'), 1);
  final (dynamic, int) w = r;
  sink(w.$1.note);
}

void recordReadCleanC() {
  final r = (It('y', 'x'), 1);
  final (dynamic, int) w = r;
  sink(w.$1.v);
}

void recordPromotedF() {
  final r = (It(source(), 'x'), 1);
  final (Object, int) w = r;
  final q = w.$1;
  if (q is It) sink(q.v);
}

void recordPromotedFieldC() {
  final r = (It(source(), 'x'), 1);
  final (Object, int) w = r;
  final q = w.$1;
  if (q is It) sink(q.note);
}

void recordPromotedCleanC() {
  final r = (It('y', 'x'), 1);
  final (Object, int) w = r;
  final q = w.$1;
  if (q is It) sink(q.v);
}

void heldHit(Loose r) {
  sink(r.x.v);
}

void heldField(Loose r) {
  sink(r.x.note);
}

void heldClean(Loose r) {
  sink(r.x.v);
}

void looseParamF() {
  final r = Loose(0);
  r.x = It(source(), 'x');
  heldHit(r);
}

void looseParamFieldC() {
  final r = Loose(0);
  r.x = It(source(), 'x');
  heldField(r);
}

void looseParamCleanC() {
  final r = Loose(0);
  r.x = It('y', 'x');
  heldClean(r);
}

dynamic made(String s) => It(s, 'x');

void putInto(Map<String, dynamic> o, dynamic e) {
  o['a'] = e;
}

void readTyped(Map<String, It> m) {
  sink(m['a']!.v);
}

class Typed {
  It f = It('y', 'x');
}

It? top;

void widePutF() {
  final m = <String, It>{};
  final Map<String, dynamic> o = m;
  o['a'] = made(source());
  sink(m['a']!.v);
}

void widePutFieldC() {
  final m = <String, It>{};
  final Map<String, dynamic> o = m;
  o['a'] = made(source());
  sink(m['a']!.note);
}

void widePutOtherC() {
  final m = <String, It>{};
  final other = <String, It>{'a': It('y', 'x')};
  final Map<String, dynamic> o = m;
  o['a'] = made(source());
  sink(other['a']!.v);
}

void widePutArgF() {
  final m = <String, It>{};
  putInto(m, made(source()));
  sink(m['a']!.v);
}

void widePutArgFieldC() {
  final m = <String, It>{};
  putInto(m, made(source()));
  sink(m['a']!.note);
}

void widePutArgOtherC() {
  final m = <String, It>{};
  final other = <String, It>{'a': It('y', 'x')};
  putInto(m, made(source()));
  sink(other['a']!.v);
}

void widePutReadArgF() {
  final m = <String, It>{};
  putInto(m, made(source()));
  readTyped(m);
}

void widePutListF() {
  final m = <It>[It('y', 'x')];
  final List<dynamic> o = m;
  o[0] = made(source());
  sink(m[0].v);
}

void widePutListForF() {
  final m = <It>[];
  final List<dynamic> o = m;
  o.add(made(source()));
  for (final e in m) {
    sink(e.v);
  }
}

void widePutListFirstF() {
  final m = <It>[];
  final List<dynamic> o = m;
  o.add(made(source()));
  sink(m.first.v);
}

void widePutFieldSlotF() {
  final t = Typed();
  t.f = made(source());
  sink(t.f.v);
}

void widePutFieldSlotFieldC() {
  final t = Typed();
  t.f = made(source());
  sink(t.f.note);
}

void widePutTopF() {
  top = made(source());
  sink(top!.v);
}

void widePutTopFieldC() {
  top = made(source());
  sink(top!.note);
}

void widePutCaptureF() {
  It? x;
  void set() {
    x = made(source());
  }

  set();
  sink(x!.v);
}

void widePutCaptureFieldC() {
  It? x;
  void set() {
    x = made(source());
  }

  set();
  sink(x!.note);
}

void widePutLocalF() {
  It x = made(source());
  sink(x.v);
}

void widePutGenericF() {
  final m = <String, It>{};
  final Map<String, dynamic> o = m;
  o['a'] = made(source());
  sink(first(m.values.toList()).v);
}
