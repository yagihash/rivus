import 'dart:convert';
import 'dart:io';

import 'package:rivus_dart/extract.dart';
import 'package:path/path.dart' as p;
import 'package:test/test.dart';

// A call of an instance member that reaches one function, of a class of the project, is written as a static call that
// takes the receiver first (`recv`); the others stay dynamic. The closed-world assumption is in Program.singleRootCandidate.
const _source = '''
class Box {
  String _v = '';
  String get v => _v;
  set v(String s) => _v = s;
  Box operator +(Box o) => o;
  String operator [](int i) => _v;
  void operator []=(int i, String s) { _v = s; }
  String show() => _v;
}

abstract class Shape {
  String name();
}

class Circle extends Shape {
  String name() => 'c';
}

class Square extends Shape {
  String name() => 's';
}

class Base {
  String go() => 'b';
}

class Derived extends Base {
  String go() => 'd';
}

void main(List<String> args) {
  var b = Box();
  b.v = args[0];
  var x = b.v;
  b += Box();
  var y = b[0];
  b[1] = x;
  b.show();
  Shape s = Circle();
  s.name();
  Base z = Derived();
  z.go();
  args.toString();
  var l = <String>[];
  l.add(y);
}
''';

void main() {
  test('a member with one candidate in the project is a static call with the receiver; the others stay dynamic', () async {
    final dir = Directory.systemTemp.createTempSync('rivus-dart-static-member');
    try {
      File(p.join(dir.path, 'pubspec.yaml')).writeAsStringSync('name: tmp_pkg\nenvironment:\n  sdk: ^3.0.0\n');
      Directory(p.join(dir.path, 'lib')).createSync();
      File(p.join(dir.path, 'lib', 'a.dart')).writeAsStringSync(_source);
      final out = StringBuffer();
      await extract(dir.path, out, deps: false);
      final lines = const LineSplitter().convert(out.toString()).map((l) => jsonDecode(l) as Map<String, dynamic>).toList();
      final fns = lines.map((m) => m['func']).whereType<Map<String, dynamic>>().toList();
      final main = fns.firstWhere((f) => (f['id'] as String).endsWith('#main'));
      final calls = <String, Map<String, dynamic>>{}; // by the end of the function it reaches, or of the symbol when dynamic
      for (final b in main['blocks'] as List) {
        for (final i in (b as Map<String, dynamic>)['instrs'] as List) {
          if (i['op'] != 'call') continue;
          final c = i['callee'] as Map<String, dynamic>;
          calls[((c['func'] ?? c['symbol']) as String).split('#').last] = c;
        }
      }
      // the getter, the setter, the operators (`+=` is `+`), `[]`, `[]=`, and a method
      for (final name in ['Box.v', 'Box.v=', 'Box.+', 'Box.[]', 'Box.[]=', 'Box.show']) {
        expect(calls[name]?['kind'], 'static', reason: '$name: $calls');
        expect(calls[name]?['recv'], isTrue, reason: name);
        expect(fns.any((f) => (f['id'] as String).endsWith('#$name')), isTrue, reason: '$name has a body');
      }
      // two candidates (an implementation, an override), and classes that are not the project's
      for (final name in ['Shape.name', 'Base.go', 'Object.toString', 'List.add']) {
        expect(calls[name]?['kind'], 'dynamic', reason: '$name: $calls');
      }
    } finally {
      dir.deleteSync(recursive: true);
    }
  }, timeout: const Timeout(Duration(minutes: 2)));
}
