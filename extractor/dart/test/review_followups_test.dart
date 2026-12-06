import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// The follow-ups of the reviews of #818 (noSuchMethod), #837 (overrides of a field by a mixin), #821 (an extension type's
// other constructor), #835 (the arguments of an enum constant) and #848 (an assert that is not reached, `p!`).
Future<List<Map<String, dynamic>>> _run(String source, {Map<String, String> more = const {}}) async {
  final dir = Directory.systemTemp.createTempSync('rivus-dart-followups');
  try {
    File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: tmp_pkg\nenvironment:\n  sdk: ^3.13.0\n');
    Directory(p.join(dir.path, 'lib')).createSync();
    File(p.join(dir.path, 'lib', 'a.dart')).writeAsStringSync(source);
    more.forEach((n, t) => File(p.join(dir.path, 'lib', n)).writeAsStringSync(t));
    final out = StringBuffer();
    await extract(dir.path, out, deps: false);
    return const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>).toList();
  } finally {
    dir.deleteSync(recursive: true);
  }
}

Map<String, Map<String, dynamic>> _funcs(List<Map<String, dynamic>> lines) => {
      for (final f in lines.map((m) => m['func']).whereType<Map<String, dynamic>>()) (f['id'] as String).split('#').last: f,
    };

List<Map<String, dynamic>> _instrs(Map<String, dynamic> f) => [
      for (final b in (f['blocks'] ?? []) as List)
        for (final i in (b as Map<String, dynamic>)['instrs'] as List) i as Map<String, dynamic>,
    ];

List<Map<String, dynamic>> _callees(Map<String, dynamic> f, String endsWith) => [
      for (final i in _instrs(f))
        if (i['op'] == 'call' && (((i['callee'] as Map)['symbol'] ?? (i['callee'] as Map)['func']) as String).endsWith(endsWith))
          i['callee'] as Map<String, dynamic>,
    ];

void main() {
  const t = Timeout(Duration(minutes: 2));

  // #818
  test('a class that implements a root class and has noSuchMethod keeps the call dynamic', () async {
    final fns = _funcs(await _run('''
class Base { void go(String s) {} }
class Fake implements Base { dynamic noSuchMethod(Invocation i) => null; }
void run(Base b) { b.go('x'); }
class Plain { void go(String s) {} }
void run2(Plain b) { b.go('x'); }
'''));
    expect(_callees(fns['run']!, 'Base.go').single['kind'], 'dynamic');
    expect(_callees(fns['run2']!, 'Plain.go').single['kind'], 'static', reason: 'no noSuchMethod: still direct');
  }, timeout: t);

  // #837
  test('a getter of a mixin that a subclass applies overrides the field; a private name only in the same library', () async {
    final fns = _funcs(await _run('''
String source() => 'x';
void sink(String s) {}
mixin M { String get f => source(); }
class A { String f = ''; String g = ''; }
class C extends A with M {}
void run(A a) { sink(a.f); sink(a.g); }
'''));
    final loads = _instrs(fns['run']!).where((i) => i['op'] == 'field_load').map((i) => i['field']).toList();
    expect(loads, ['g']);
    final f = _callees(fns['run']!, 'A.f').single;
    expect(f['kind'], 'dynamic');
    expect((f['candidates'] as List).map((c) => (c as String).split('#').last).toList(), ['A.f', 'M.f']);
  }, timeout: t);

  test('a private getter of a mixin of another library does not override the field', () async {
    final fns = _funcs(await _run('''
import 'b.dart';
class A { String _f = ''; }
class C extends A with M {}
String run(A a) => a._f;
''', more: {'b.dart': "mixin M { String get _f => 'x'; }\n"}));
    expect(_instrs(fns['run']!).where((i) => i['op'] == 'field_load').map((i) => i['field']).toList(), ['_f']);
  }, timeout: t);

  // #821
  test('another constructor of an extension type does not leave the primary one without a body', () async {
    final fns = _funcs(await _run('''
extension type Meters(String s) {
  Meters.k(String s) : this(s);
}
void run(String x) { Meters.k(x); Meters(x); }
'''));
    expect(fns.keys, containsAll(['Meters.new', 'Meters.k']));
    expect(_instrs(fns['Meters.new']!).where((i) => i['op'] == 'field_store'), isNotEmpty);
    expect(_callees(fns['Meters.k']!, 'Meters.new'), isNotEmpty);
  }, timeout: t);

  // #835
  test('the argument of an enum constant reaches the parameter of E.new', () async {
    final fns = _funcs(await _run('''
String src() => 'x';
enum E(final String s) {
  a(src());
}
'''));
    final inits = fns.entries.where((e) => e.key.endsWith('E.a\$init')).toList();
    expect(inits, hasLength(1), reason: '${fns.keys}');
    expect(_callees(inits.single.value, 'src'), isNotEmpty);
    expect(_callees(inits.single.value, 'E.new'), isNotEmpty);
  }, timeout: t);

  // #848
  test('an assert that is not reached makes no block and no edge; p! throws on null', () async {
    final fns = _funcs(await _run('''
void f(int x) {
  try {
    return;
    assert(x > 0);
  } catch (e) {
    print(e);
  }
}
void g(int? v) {
  var [w!] = [v];
  print(w);
}
'''));
    final f = fns['f']!;
    final thrown = [for (final b in f['blocks'] as List) if ((b as Map)['term']?['kind'] == 'throw') b];
    expect(thrown, isEmpty);
    final exc = [
      for (final b in f['blocks'] as List)
        for (final e in ((b as Map)['succs'] ?? []) as List)
          if ((e as Map)['kind'] == 'exception') e,
    ];
    expect(exc, isEmpty, reason: 'nothing before the catch can throw');
    final g = fns['g']!;
    expect([for (final b in g['blocks'] as List) if ((b as Map)['term']?['kind'] == 'throw') b], isNotEmpty);
  }, timeout: t);
}
