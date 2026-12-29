import 'dart:io';

import 'package:analyzer/dart/analysis/analysis_context_collection.dart';
import 'package:analyzer/dart/analysis/results.dart';
import 'package:path/path.dart' as p;
import 'package:rivus_dart/signature.dart';
import 'package:test/test.dart';

const source = '''
import 'src/dep.dart';
export 'src/dep.dart';

typedef Headers = Map<String, String>;
typedef Name = String?;
typedef Items<T extends num> = List<T>;
class Bounded<T extends num> {}
void bounded(Bounded a, Bounded<int> b, List<Bounded> c, Items d, Items<int> e) {}
typedef Id<T extends Missing> = T;
void unresolved(Id<int> a) {}
Missing lost() => throw 1;
void lostList(List<Missing> a) {}

class Client {
  Client({this.name = ''});
  final String name;
  String? agent;
  Future<Response> get(Uri url, {Headers? headers}) => throw '';
  static Client of(Object o) => Client();
  void log(String a, [int? level]) {}
}

class Box<T> {
  T load() => throw '';
  List<R> map<R extends num>(R Function(T) f) => [];
}

(int, {String tag}) pair(Object? o) => (1, tag: '');
void run(String command, List<String> args, void Function(int code) done) {}
dynamic raw(List l, FutureOrFn f) => 0;
void send({String? to, int? size}) {}
void greet(Name n, String s) {}
typedef FutureOrFn = Never Function();
''';

const dep = 'class Response {}\nString shout(String s) => s;\nclass Horn { Horn(int n); String blow(int n) => ""; set tone(int n) {} }\nString get lvl => "";\nset lvl(String s) {}\nString plain = "";';

void main() {
  late Directory dir;
  late SignatureIndex index;
  setUpAll(() async {
    dir = Directory.systemTemp.createTempSync('rivus-dart-signature');
    final root = dir.resolveSymbolicLinksSync();
    void write(String name, String text) => File(p.join(root, name))
      ..createSync(recursive: true)
      ..writeAsStringSync(text);
    write('lib/main.dart', source);
    write('lib/src/dep.dart', dep);
    final session = AnalysisContextCollection(includedPaths: [root]).contextFor(p.join(root, 'lib/main.dart')).currentSession;
    final lib = await session.getResolvedLibrary(p.join(root, 'lib/main.dart')) as ResolvedLibraryResult;
    index = SignatureIndex([lib.element]);
  });
  tearDownAll(() => dir.deleteSync(recursive: true));

  void check(String member, String? signature, SignatureCheck want) {
    final symbol = 'file://${p.join(dir.resolveSymbolicLinksSync(), 'lib/main.dart')}#$member';
    expect(index.check(symbol, signature), want, reason: '$member: $signature');
  }

  void matches(String member, String signature) => check(member, signature, SignatureCheck.match);
  void differs(String member, String signature) => check(member, signature, SignatureCheck.mismatch);

  test('a function is found by the name that a library exports it under', () {
    matches('shout', 'String Function(String)');
    differs('shout', 'String Function(int)');
    matches('Horn.blow', 'String Function(int)');
    differs('Horn.blow', 'String Function(String)');
    matches('Horn.new', 'Horn Function(int)');
    differs('Horn.tone', 'void Function(String)');
    check('Horn.gone', null, SignatureCheck.notFound);
    // a top-level getter and setter, written or made for a variable
    for (final name in ['lvl', 'plain']) {
      matches(name, 'void Function(String)');
      matches(name, 'String Function()');
      differs(name, 'void Function(int)');
    }
  });

  test('a function, and another type of a parameter', () {
    check('run', null, SignatureCheck.match);
    // as internal/sigcheck reads it: no signature
    check('run', '', SignatureCheck.match);
    matches('run', 'void Function(String, List<String>, void Function(int))');
    matches('run', 'void Function(String cmd, List<String> rest, void Function(int c) then)');
    differs('run', 'void Function(Uri, List<String>, void Function(int))');
    differs('run', 'void Function(String, List<String>)');
    differs('run', 'void Function(String, List<int>, void Function(int))');
    differs('run', 'void Function(String?, List<String>, void Function(int))');
    differs('run', 'int Function(String, List<String>, void Function(int))');
    check('run', 'String', SignatureCheck.unreadable);
    check('run', 'void Function(', SignatureCheck.unreadable);
  });

  test('named and optional parameters', () {
    matches('Client.get', 'Future<Response> Function(Uri, {Headers? headers})');
    matches('Client.get', 'Future<http.Response> Function(Uri, {Map<String, String>? headers})');
    differs('Client.get', 'Future<Response> Function(Uri, {Headers? header})');
    differs('Client.get', 'Future<Response> Function(Uri, {required Headers? headers})');
    differs('Client.get', 'Future<Response> Function(Uri, [Headers? headers])');
    differs('Client.get', 'Future<Response> Function(Uri)');
    matches('Client.log', 'void Function(String, [int?])');
    differs('Client.log', 'void Function(String, int?)');
  });

  test('the order of the named parameters', () {
    matches('send', 'void Function({int? size, String? to})');
    differs('send', 'void Function({int? to, String? size})');
  });

  test('a typedef of a nullable type', () {
    matches('greet', 'void Function(Name, String)');
    matches('greet', 'void Function(Name?, String)');
    matches('greet', 'void Function(String?, String)');
    differs('greet', 'void Function(String, String)');
    differs('greet', 'void Function(Name, Name)');
  });

  test('constructors, static methods, getters and setters', () {
    matches('Client.new', 'Client Function({String name})');
    differs('Client.new', 'Client Function({int name})');
    matches('Client.of', 'Client Function(Object)');
    matches('Client.name', 'String Function()');
    differs('Client.name', 'int Function()');
    matches('Client.agent', 'String? Function()');
    matches('Client.agent', 'void Function(String?)');
    differs('Client.agent', 'void Function(int)');
  });

  test('generics', () {
    matches('Box.load', 'T Function()');
    differs('Box.load', 'int Function()');
    matches('Box.map', 'List<R> Function<R extends num>(R Function(T))');
    matches('Box.map', 'List<S> Function<S extends num>(S Function(T))');
    differs('Box.map', 'List<R> Function<R>(R Function(T))');
    differs('Box.map', 'List<R> Function<R extends int>(R Function(T))');
    differs('Box.map', 'List<num> Function(num Function(T))');
  });

  test('a generic name without type arguments is filled with the bounds', () {
    matches('bounded', 'void Function(Bounded, Bounded<int>, List<Bounded>, Items, Items<int>)');
    matches('bounded', 'void Function(Bounded<num>, Bounded<int>, List<Bounded<num>>, Items<num>, Items<int>)');
    // a raw name is not any type argument
    differs('bounded', 'void Function(Bounded, Bounded, List<Bounded>, Items, Items<int>)');
    differs('bounded', 'void Function(Bounded, Bounded<int>, List<Bounded>, Items, Items)');
    // a bound that does not resolve fills nothing
    differs('unresolved', 'void Function(Id)');
    matches('unresolved', 'void Function(Id<int>)');
  });

  test('records, dynamic and Never', () {
    matches('pair', '(int, {String tag}) Function(Object?)');
    differs('pair', '(int, {String name}) Function(Object?)');
    differs('pair', '(int,) Function(Object?)');
    matches('raw', 'dynamic Function(List, FutureOrFn)');
    matches('raw', 'dynamic Function(List<dynamic>, Never Function())');
    differs('raw', 'dynamic Function(List<int>, FutureOrFn)');
  });

  test('a signature that is no function type is said so, whatever the name', () {
    for (final signature in ['func(string)', 'List<int>', 'void Function(int); class A {}']) {
      check('shout', signature, SignatureCheck.unreadable);
      check('walk', signature, SignatureCheck.unreadable);
    }
  });

  test('a type that does not resolve cannot be told, and the types of a name are listed', () {
    check('lost', 'void Function()', SignatureCheck.typeErrors);
    check('lostList', 'void Function(List<int>)', SignatureCheck.typeErrors);
    final at = 'file://${p.join(dir.resolveSymbolicLinksSync(), 'lib/main.dart')}#';
    expect(index.types('${at}shout'), ['String Function(String)']);
  });

  test('a name that the program does not have', () {
    check('walk', null, SignatureCheck.notFound);
    check('Client.post', 'void Function()', SignatureCheck.notFound);
    check('Server.get', null, SignatureCheck.notFound);
    expect(index.check('package:http/http.dart#get'), SignatureCheck.notFound);
  });
}
