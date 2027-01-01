// Calls the functions of the core library whose built-in model has a row of calls (the function calls a function
// it is given) with a closure that records what it was called with, and writes what came out as JSON.
// cmd/rivus TestZooCallbacksDart holds the rows to it (the same check as Go and Rust, zoo_callbacks_test.go): the
// answer is the run, not the model.
//
// The receiver has the marker RECV (its elements); what the closures return is the marker "Ж".
import 'dart:convert';

class Rec {
  int calls = 0;
  List<String> params = [];
  void see(List<Object?> p) {
    if (calls == 0) params = p.map((e) => '$e').toList();
    calls++;
  }
}

final out = <Map<String, Object?>>[];

void add(String symbol, Map<String, String> markers, Rec r, Object? result) {
  out.add({'symbol': symbol, 'markers': markers, 'calls': r.calls, 'params': r.params, 'result': '$result'});
}

// addFn is add for one closure of a call that has two (Map.update): fn says which, as the model names it.
void addFn(String symbol, String fn, Map<String, String> markers, Rec r, Object? result) {
  out.add({'symbol': symbol, 'fn': fn, 'markers': markers, 'calls': r.calls, 'params': r.params, 'result': '$result'});
}

// addRow is add for one row of a function whose rows stand for different forms of the call.
void addRow(String symbol, int row, Map<String, String> markers, Rec r, Object? result) {
  out.add({'symbol': symbol, 'row': row, 'markers': markers, 'calls': r.calls, 'params': r.params, 'result': '$result'});
}

const recv = {'recv': 'RECV'};
const elem = {'recv[]': 'RECV'};
// a map: the key and the value have a marker each
const entry = {'recv[k]': 'KEY', 'recv[]': 'RECV'};

Future<void> main() async {
  {
    final r = Rec();
    final res = <String>['RECV'].map((x) { r.see([x]); return 'Ж'; }).toList();
    add('dart:core#List.map', {'recv[]': 'RECV'}, r, res);
  }
  {
    final r = Rec();
    final Iterable<String> it = Iterable<String>.generate(1, (_) => 'RECV');
    final res = it.map((x) { r.see([x]); return 'Ж'; }).toList();
    add('dart:core#Iterable.map', {'recv[]': 'RECV'}, r, res);
  }
  {
    final r = Rec();
    final Iterable<String> it = Iterable<String>.generate(1, (_) => 'RECV');
    final res = it.where((x) { r.see([x]); return true; }).toList();
    add('dart:core#Iterable.where', elem, r, res);
  }
  {
    final r = Rec();
    final Iterable<String> it = Iterable<String>.generate(1, (_) => 'RECV');
    final res = it.firstWhere((x) { r.see([x]); return true; });
    add('dart:core#Iterable.firstWhere', elem, r, res);
  }
  {
    final r = Rec();
    final Iterable<String> it = Iterable<String>.generate(1, (_) => 'RECV');
    final res = it.singleWhere((x) { r.see([x]); return true; });
    add('dart:core#Iterable.singleWhere', elem, r, res);
  }
  {
    final r = Rec();
    final Iterable<String> it = Iterable<String>.generate(1, (_) => 'RECV');
    final res = it.expand((x) { r.see([x]); return <String>['Ж']; }).toList();
    add('dart:core#Iterable.expand', elem, r, res);
  }
  {
    final r = Rec();
    final Iterable<String> it = Iterable<String>.generate(1, (_) => 'RECV');
    final res = it.lastWhere((x) { r.see([x]); return true; });
    add('dart:core#Iterable.lastWhere', elem, r, res);
  }
  {
    final r = Rec();
    final Iterable<String> it = Iterable<String>.generate(1, (_) => 'RECV');
    final res = it.any((x) { r.see([x]); return false; });
    add('dart:core#Iterable.any', elem, r, res);
  }
  {
    final r = Rec();
    final Iterable<String> it = Iterable<String>.generate(1, (_) => 'RECV');
    final res = it.every((x) { r.see([x]); return true; });
    add('dart:core#Iterable.every', elem, r, res);
  }
  {
    final r = Rec();
    final Iterable<String> it = Iterable<String>.generate(1, (_) => 'RECV');
    it.forEach((x) { r.see([x]); });
    add('dart:core#Iterable.forEach', {'recv[]': 'RECV'}, r, '');
  }
  {
    final r = Rec();
    final l = <String>['RECV'];
    l.removeWhere((x) { r.see([x]); return false; });
    add('dart:core#List.removeWhere', elem, r, l);
  }
  {
    final r = Rec();
    final l = <String>['RECV'];
    l.retainWhere((x) { r.see([x]); return true; });
    add('dart:core#List.retainWhere', elem, r, l);
  }
  {
    final r = Rec();
    final s = <String>{'RECV'};
    s.removeWhere((x) { r.see([x]); return false; });
    add('dart:core#Set.removeWhere', elem, r, s);
  }
  {
    final r = Rec();
    final s = <String>{'RECV'};
    s.retainWhere((x) { r.see([x]); return true; });
    add('dart:core#Set.retainWhere', elem, r, s);
  }
  {
    final r = Rec();
    final res = <String>['RECV'].indexWhere((x) { r.see([x]); return true; });
    add('dart:core#List.indexWhere', elem, r, res);
  }
  {
    final r = Rec();
    final res = <String>['RECV'].lastIndexWhere((x) { r.see([x]); return true; });
    add('dart:core#List.lastIndexWhere', elem, r, res);
  }
  {
    final r = Rec();
    final m = <String, String>{'KEY': 'RECV'};
    m.removeWhere((k, v) { r.see([k, v]); return false; });
    add('dart:core#Map.removeWhere', entry, r, m);
  }
  {
    final r = Rec();
    final res = <String, String>{'KEY': 'RECV'}.map((k, v) { r.see([k, v]); return MapEntry('Ж', 'Ж'); });
    add('dart:core#Map.map', entry, r, res);
  }
  {
    final r = Rec();
    final Iterable<String> it = Iterable<String>.generate(1, (_) => 'RECV');
    final res = it.takeWhile((x) { r.see([x]); return true; }).toList();
    add('dart:core#Iterable.takeWhile', elem, r, res);
  }
  {
    final r = Rec();
    final Iterable<String> it = Iterable<String>.generate(1, (_) => 'RECV');
    final res = it.skipWhile((x) { r.see([x]); return false; }).toList();
    add('dart:core#Iterable.skipWhile', elem, r, res);
  }
  {
    final r = Rec();
    final l = <String>['RECV', 'RECV'];
    l.sort((a, b) { r.see([a, b]); return 0; });
    add('dart:core#List.sort', elem, r, l);
  }
  {
    final r = Rec();
    final res = <String>['RECV', 'RECV'].reduce((a, b) { r.see([a, b]); return 'Ж'; });
    add('dart:core#Iterable.reduce', elem, r, res);
  }
  {
    final r = Rec();
    final res = <String>['RECV'].fold<String>('INIT', (a, b) { r.see([a, b]); return 'Ж'; });
    add('dart:core#Iterable.fold', {'arg0': 'INIT', 'recv[]': 'RECV'}, r, res);
  }
  {
    final r = Rec();
    final res = List<String>.generate(1, (i) { r.see([i]); return 'Ж'; });
    add('dart:core#List.generate', {}, r, res);
  }
  {
    final r = Rec();
    final res = Iterable<String>.generate(1, (i) { r.see([i]); return 'Ж'; }).toList();
    add('dart:core#Iterable.generate', {}, r, res);
  }
  // a forEach on a List or a Set is written by the extractor as Iterable.forEach (they inherit it), so it is the one row
  {
    final r = Rec();
    <String, String>{'KEY': 'RECV'}.forEach((k, v) { r.see([k, v]); });
    add('dart:core#Map.forEach', entry, r, '');
  }
  {
    final r = Rec();
    final res = <String, String>{}.putIfAbsent('k', () { r.see([]); return 'Ж'; });
    add('dart:core#Map.putIfAbsent', recv, r, res);
  }
  // update(key, update, ifAbsent: ...) runs one of its two closures, so each is observed by a call of its own. The result
  // printed is the values of the map: the cell that `ret: recv[]` writes. The key has a marker too (recv[k]): update is given
  // the old value, never the key.
  {
    final r = Rec();
    final m = <String, String>{'KEY': 'RECV'};
    m.update('KEY', (v) { r.see([v]); return 'Ж'; }, ifAbsent: () => 'x');
    addFn('dart:core#Map.update', 'arg1', {'recv[]': 'RECV', 'recv[k]': 'KEY'}, r, m.values.toList());
  }
  {
    final r = Rec();
    final m = <String, String>{};
    m.update('KEY', (v) => 'x', ifAbsent: () { r.see([]); return 'Ж'; });
    addFn('dart:core#Map.update', 'arg2', {'recv[]': 'RECV', 'recv[k]': 'KEY'}, r, m.values.toList());
  }
  // Function.apply(f, positional, named): one observation per row of the model (the positional form, the named values in
  // parameter 0 when f has only named parameters, and in parameter k after k positional, up to 7).
  {
    final r = Rec();
    final res = Function.apply((String x) { r.see([x]); return 'Ж'; }, ['RECV']);
    addRow('dart:core#Function.apply', 0, {'arg1[]': 'RECV'}, r, res);
  }
  {
    final r = Rec();
    final res = Function.apply(({String? n}) { r.see([n]); return 'Ж'; }, [], {#n: 'RECV'});
    addRow('dart:core#Function.apply', 1, {'arg2[]': 'RECV'}, r, res);
  }
  {
    final r = Rec();
    final res = Function.apply((String p, {String? n}) { r.see([p, n]); return 'Ж'; }, ['P'], {#n: 'RECV'});
    addRow('dart:core#Function.apply', 2, {'arg2[]': 'RECV'}, r, res);
  }
  {
    final r = Rec();
    final res = Function.apply((String a, String b, {String? n}) { r.see([a, b, n]); return 'Ж'; }, ['P', 'P'], {#n: 'RECV'});
    addRow('dart:core#Function.apply', 3, {'arg2[]': 'RECV'}, r, res);
  }
  {
    final r = Rec();
    final res = Function.apply((String a, String b, String c, {String? n}) { r.see([a, b, c, n]); return 'Ж'; }, ['P', 'P', 'P'], {#n: 'RECV'});
    addRow('dart:core#Function.apply', 4, {'arg2[]': 'RECV'}, r, res);
  }
  {
    final r = Rec();
    final res = Function.apply((String a, String b, String c, String d, {String? n}) { r.see([a, b, c, d, n]); return 'Ж'; }, ['P', 'P', 'P', 'P'], {#n: 'RECV'});
    addRow('dart:core#Function.apply', 5, {'arg2[]': 'RECV'}, r, res);
  }
  {
    final r = Rec();
    final res = Function.apply((String a, String b, String c, String d, String e, {String? n}) { r.see([a, b, c, d, e, n]); return 'Ж'; }, ['P', 'P', 'P', 'P', 'P'], {#n: 'RECV'});
    addRow('dart:core#Function.apply', 6, {'arg2[]': 'RECV'}, r, res);
  }
  {
    final r = Rec();
    final res = Function.apply((String a, String b, String c, String d, String e, String f, {String? n}) { r.see([a, b, c, d, e, f, n]); return 'Ж'; }, ['P', 'P', 'P', 'P', 'P', 'P'], {#n: 'RECV'});
    addRow('dart:core#Function.apply', 7, {'arg2[]': 'RECV'}, r, res);
  }
  {
    final r = Rec();
    final res = Function.apply((String a, String b, String c, String d, String e, String f, String g, {String? n}) { r.see([a, b, c, d, e, f, g, n]); return 'Ж'; }, ['P', 'P', 'P', 'P', 'P', 'P', 'P'], {#n: 'RECV'});
    addRow('dart:core#Function.apply', 8, {'arg2[]': 'RECV'}, r, res);
  }
  {
    final r = Rec();
    final res = await Future<String>.value('RECV').then((x) { r.see([x]); return 'Ж'; });
    add('dart:async#Future.then', recv, r, res);
  }
  {
    final r = Rec();
    final res = await Future<String>.error('RECV').catchError((Object e) { r.see([e]); return 'Ж'; });
    add('dart:async#Future.catchError', recv, r, res);
  }
  {
    final r = Rec();
    final res = await Future<String>.value('RECV').whenComplete(() { r.see([]); return 'Ж'; });
    add('dart:async#Future.whenComplete', recv, r, res);
  }
  {
    final r = Rec();
    final res = await Stream<String>.value('RECV').map((x) { r.see([x]); return 'Ж'; }).toList();
    add('dart:async#Stream.map', recv, r, res);
  }
  {
    final r = Rec();
    final res = await Stream<String>.value('RECV').asyncMap((x) async { r.see([x]); return 'Ж'; }).toList();
    add('dart:async#Stream.asyncMap', recv, r, res);
  }
  {
    final r = Rec();
    final res = await Stream<String>.value('RECV').where((x) { r.see([x]); return true; }).toList();
    add('dart:async#Stream.where', recv, r, res);
  }
  {
    final r = Rec();
    final sub = Stream<String>.value('RECV').listen((x) { r.see([x]); });
    await sub.asFuture<void>();
    add('dart:async#Stream.listen', recv, r, '');
  }
  // the handler that onData sets replaces the one of the listen; the subscription is paused until it is set, so no event is lost
  {
    final r = Rec();
    final sub = Stream<String>.value('RECV').listen((x) {});
    sub.pause();
    sub.onData((x) { r.see([x]); });
    sub.resume();
    await sub.asFuture<void>();
    add('dart:async#StreamSubscription.onData', recv, r, '');
  }
  {
    final r = Rec();
    await Stream<String>.value('RECV').forEach((x) { r.see([x]); });
    add('dart:async#Stream.forEach', recv, r, '');
  }
  // the reviver is called with the key and the value of each entry, and last with the whole, whose result is the result.
  // Rec keeps the first call: the key and the value of the one entry, both of which are made of the text.
  {
    final r = Rec();
    final res = jsonDecode('{"RECV":"RECV"}', reviver: (k, v) { r.see([k, v]); return 'Ж'; });
    add('dart:convert#jsonDecode', {'arg0': 'RECV'}, r, res);
  }
  {
    final r = Rec();
    final res = json.decode('{"RECV":"RECV"}', reviver: (k, v) { r.see([k, v]); return 'Ж'; });
    add('dart:convert#JsonCodec.decode', {'arg0': 'RECV'}, r, res);
  }
  print(jsonEncode(out));
}
