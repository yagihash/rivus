import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;
import 'package:rivus_dart/extract.dart';
import 'package:test/test.dart';

// The calls that the source makes without writing them (a call that is not written still has an edge in the graph): the constructor that a class has by
// default, the toString of an interpolated value, the operators of a pattern, a redirecting factory, the initializer that a
// first read runs, and the iterator of an Iterable.
void main() {
  late Directory dir;
  setUp(() => dir = Directory.systemTemp.createTempSync('rivus-dart-implicit'));
  tearDown(() => dir.deleteSync(recursive: true));

  /// The calls of each function: `callee` of a call that has a function, `name:symbol` of a dynamic one that has no candidate.
  Future<Map<String, Set<String>>> calls(String source) async {
    File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: app\nenvironment:\n  sdk: ^3.0.0\n');
    final f = File(p.join(dir.path, 'lib/main.dart'));
    f.parent.createSync(recursive: true);
    f.writeAsStringSync(source);
    final r = await Process.run(Platform.resolvedExecutable, ['pub', 'get', '--offline'], workingDirectory: dir.path);
    expect(r.exitCode, 0, reason: '${r.stdout}${r.stderr}');
    final out = StringBuffer();
    await extract(dir.path, out);
    final lines = const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>);
    final res = <String, Set<String>>{};
    String short(String id) => id.split('#').last;
    for (final m in lines.where((m) => m['kind'] == 'func')) {
      for (final b in (m['func']['blocks'] as List)) {
        for (final i in ((b['instrs'] ?? []) as List)) {
          if (i['op'] != 'call') continue;
          final c = i['callee'] as Map<String, dynamic>;
          final into = res[short(m['func']['id'] as String)] ??= {};
          if (c['kind'] == 'static' && c['func'] != null) {
            into.add(short(c['func'] as String));
          } else if (c['kind'] == 'dynamic' && (c['candidates'] as List).isEmpty) {
            into.add('?${short(c['symbol'] as String)}');
          } else if (c['kind'] == 'dynamic') {
            into.addAll((c['candidates'] as List).map((x) => short(x as String)));
          }
        }
      }
    }
    return res;
  }

  test('the default constructor of a class calls the one of its superclass, through the mixins it applies', () async {
    final c = await calls('class Base {}\n'
        'mixin M on Base {}\n'
        'class Mid extends Base {}\n'
        'class Top extends Mid with M {}\n'
        'class AB extends Base with M {}\n'
        'class Alias = Base with M;\n'
        'void main() { Top(); AB(); Alias(); }\n');
    expect(c['Mid.new'], contains('Base.new'));
    expect(c['Top.new'], contains('Mid.new'));
    expect(c['AB.new'], contains('Base.new'));
    expect(c['Alias.new'], contains('Base.new'));
    expect(c['main'], containsAll(['Top.new', 'AB.new', 'Alias.new']));
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('a class of the SDK has no constructor that is called', () async {
    final c = await calls('class E extends Error {}\nclass P {}\nvoid main() { E(); P(); }\n');
    expect(c['E.new'], isNull);
    expect(c['P.new'], isNull);
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('the toString of an interpolated value, when some code is behind it', () async {
    final c = await calls('class Tag { @override String toString() => "t"; }\n'
        'class Plain {}\n'
        'String f(Tag t, Plain p, int n) => "\$t \$p \$n";\n'
        'void main() { f(Tag(), Plain(), 1); }\n');
    expect(c['f'], contains('Tag.toString'));
    expect(c['f'], isNot(contains('?Object.toString')));
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('the operators of a constant pattern and of a relational pattern', () async {
    final c = await calls('class Num { const Num(this.v); final int v;\n'
        '  bool operator <(Num o) => v < o.v;\n'
        '  @override bool operator ==(Object o) => o is Num && o.v == v;\n'
        '  @override int get hashCode => v; }\n'
        'int f(Num n) { switch (n) { case const Num(5): return 1; case < const Num(3): return 2; default: return 3; } }\n'
        'int g(int i) { switch (i) { case 5: return 1; case < 3: return 2; default: return 3; } }\n'
        'void main() { f(const Num(1)); g(1); }\n');
    expect(c['f'], containsAll(['Num.==', 'Num.<']));
    expect(c['g'], isNull);
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('a call of a redirecting factory goes to the constructor it redirects to, through a chain', () async {
    final c = await calls('class Dot { final int n; Dot._(this.n);\n'
        '  factory Dot(int n) = Dot.mid;\n'
        '  factory Dot.mid(int n) = Dot._;\n'
        '}\n'
        'Dot f() => Dot(1);\n'
        'void main() { f(); }\n');
    expect(c['f'], contains('Dot._'));
    expect(c['f'], isNot(contains('Dot.new')));
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('the first read of a variable whose initializer calls something, and a loop over an Iterable', () async {
    final c = await calls('int compute() => 1;\n'
        'int lazy = compute();\n'
        'int plain = 5;\n'
        'class C { static int s = compute(); late int l = compute(); }\n'
        'Iterable<int> gen() sync* { yield 1; }\n'
        'int f(C c, List<int> xs) { var t = lazy + plain + C.s + c.l; for (final x in gen()) { t += x; } for (final x in xs) { t += x; } return t; }\n'
        'void main() { f(C(), []); }\n');
    expect(c['f'], contains('?lazy\$init'));
    expect(c['f'], contains('?C.s\$init'));
    // the initializer of a `late` field is a function of the object, which the read calls
    expect(c['f'], contains('C.l\$init'));
    expect(c['f'], isNot(contains('?plain\$init')));
    expect(c['f'], contains('?Iterable.iterator'));
  }, timeout: const Timeout(Duration(minutes: 2)));

  test('an await for over a Stream, and a yield* of one in an async* generator, say where the body of a generator runs from', () async {
    final c = await calls('Stream<int> gen() async* { yield 1; }\n'
        'Iterable<int> syn() sync* { yield 1; }\n'
        'Future<int> f() async { var t = 0; await for (final x in gen()) { t += x; } return t; }\n'
        'Stream<int> g() async* { yield* gen(); }\n'
        'Iterable<int> h() sync* { yield* syn(); }\n'
        'void main() { f(); g(); h(); }\n');
    expect(c['f'], contains('?Stream.await-for'));
    expect(c['g'], contains('?Stream.await-for'));
    expect(c['h'], isNot(contains('?Stream.await-for')));
    expect(c['h'], isNot(contains('?Iterable.iterator')));
  }, timeout: const Timeout(Duration(minutes: 2)));
}
