// A function that is handed to a function of a list or a set is called with its elements: a field of an element
// object that holds the source is read (the name ends in N: a finding) or another field is (C: none). Str: the elements are
// strings. Each case is one line. (cmd/rivus/dart_callbackelem_test.go)
import 'package:collection/collection.dart';
import 'lib.dart';

typedef F = String Function();

// The functions are put in a set of a field by a method: a callback calls them (CapturedN: a function captured the source).
class Reg {
  final Set<F> l = {};
  void on(F f) {
    l.add(f);
  }
}

// The same with a list that a method inserts into (the element is put by the model of List.insert).
class Ins {
  final List<F> l = [];
  void on(F f) {
    l.insert(0, f);
  }
}

class T {
  final String f;
  final String g;
  T(this.f, this.g);
}

void whereFieldN() { [T(source(), 'x')].where((v) { sink(v.f); return true; }).toList(); }
void whereOtherC() { [T(source(), 'x')].where((v) { sink(v.g); return true; }).toList(); }
void whereStrN() { [source()].where((v) { sink(v); return true; }).toList(); }
void firstWhereFieldN() { [T(source(), 'x')].firstWhere((v) { sink(v.f); return true; }); }
void firstWhereOtherC() { [T(source(), 'x')].firstWhere((v) { sink(v.g); return true; }); }
void firstWhereStrN() { [source()].firstWhere((v) { sink(v); return true; }); }
void lastWhereFieldN() { [T(source(), 'x')].lastWhere((v) { sink(v.f); return true; }); }
void lastWhereOtherC() { [T(source(), 'x')].lastWhere((v) { sink(v.g); return true; }); }
void lastWhereStrN() { [source()].lastWhere((v) { sink(v); return true; }); }
void singleWhereFieldN() { [T(source(), 'x')].singleWhere((v) { sink(v.f); return true; }); }
void singleWhereOtherC() { [T(source(), 'x')].singleWhere((v) { sink(v.g); return true; }); }
void singleWhereStrN() { [source()].singleWhere((v) { sink(v); return true; }); }
void expandFieldN() { [T(source(), 'x')].expand((v) { sink(v.f); return [1]; }).toList(); }
void expandOtherC() { [T(source(), 'x')].expand((v) { sink(v.g); return [1]; }).toList(); }
void expandStrN() { [source()].expand((v) { sink(v); return [1]; }).toList(); }
void anyFieldN() { [T(source(), 'x')].any((v) { sink(v.f); return true; }); }
void anyOtherC() { [T(source(), 'x')].any((v) { sink(v.g); return true; }); }
void anyStrN() { [source()].any((v) { sink(v); return true; }); }
void everyFieldN() { [T(source(), 'x')].every((v) { sink(v.f); return true; }); }
void everyOtherC() { [T(source(), 'x')].every((v) { sink(v.g); return true; }); }
void everyStrN() { [source()].every((v) { sink(v); return true; }); }
void takeWhileFieldN() { [T(source(), 'x')].takeWhile((v) { sink(v.f); return true; }).toList(); }
void takeWhileOtherC() { [T(source(), 'x')].takeWhile((v) { sink(v.g); return true; }).toList(); }
void takeWhileStrN() { [source()].takeWhile((v) { sink(v); return true; }).toList(); }
void skipWhileFieldN() { [T(source(), 'x')].skipWhile((v) { sink(v.f); return true; }).toList(); }
void skipWhileOtherC() { [T(source(), 'x')].skipWhile((v) { sink(v.g); return true; }).toList(); }
void skipWhileStrN() { [source()].skipWhile((v) { sink(v); return true; }).toList(); }
void listRemoveWhereFieldN() { [T(source(), 'x')].removeWhere((v) { sink(v.f); return true; }); }
void listRemoveWhereOtherC() { [T(source(), 'x')].removeWhere((v) { sink(v.g); return true; }); }
void listRemoveWhereStrN() { [source()].removeWhere((v) { sink(v); return true; }); }
void retainWhereFieldN() { [T(source(), 'x')].retainWhere((v) { sink(v.f); return true; }); }
void retainWhereOtherC() { [T(source(), 'x')].retainWhere((v) { sink(v.g); return true; }); }
void retainWhereStrN() { [source()].retainWhere((v) { sink(v); return true; }); }
void indexWhereFieldN() { [T(source(), 'x')].indexWhere((v) { sink(v.f); return true; }); }
void indexWhereOtherC() { [T(source(), 'x')].indexWhere((v) { sink(v.g); return true; }); }
void indexWhereStrN() { [source()].indexWhere((v) { sink(v); return true; }); }
void lastIndexWhereFieldN() { [T(source(), 'x')].lastIndexWhere((v) { sink(v.f); return true; }); }
void lastIndexWhereOtherC() { [T(source(), 'x')].lastIndexWhere((v) { sink(v.g); return true; }); }
void lastIndexWhereStrN() { [source()].lastIndexWhere((v) { sink(v); return true; }); }
void setRemoveWhereFieldN() { ({T(source(), 'x')}).removeWhere((v) { sink(v.f); return true; }); }
void setRemoveWhereOtherC() { ({T(source(), 'x')}).removeWhere((v) { sink(v.g); return true; }); }
void setRemoveWhereStrN() { ({source()}).removeWhere((v) { sink(v); return true; }); }
void setRetainWhereFieldN() { ({T(source(), 'x')}).retainWhere((v) { sink(v.f); return true; }); }
void setRetainWhereOtherC() { ({T(source(), 'x')}).retainWhere((v) { sink(v.g); return true; }); }
void setRetainWhereStrN() { ({source()}).retainWhere((v) { sink(v); return true; }); }
void firstWhereOrNullFieldN() { [T(source(), 'x')].firstWhereOrNull((v) { sink(v.f); return true; }); }
void firstWhereOrNullOtherC() { [T(source(), 'x')].firstWhereOrNull((v) { sink(v.g); return true; }); }
void firstWhereOrNullStrN() { [source()].firstWhereOrNull((v) { sink(v); return true; }); }
void lastWhereOrNullFieldN() { [T(source(), 'x')].lastWhereOrNull((v) { sink(v.f); return true; }); }
void lastWhereOrNullOtherC() { [T(source(), 'x')].lastWhereOrNull((v) { sink(v.g); return true; }); }
void lastWhereOrNullStrN() { [source()].lastWhereOrNull((v) { sink(v); return true; }); }
void singleWhereOrNullFieldN() { [T(source(), 'x')].singleWhereOrNull((v) { sink(v.f); return true; }); }
void singleWhereOrNullOtherC() { [T(source(), 'x')].singleWhereOrNull((v) { sink(v.g); return true; }); }
void singleWhereOrNullStrN() { [source()].singleWhereOrNull((v) { sink(v); return true; }); }
void whereNotFieldN() { [T(source(), 'x')].whereNot((v) { sink(v.f); return true; }); }
void whereNotOtherC() { [T(source(), 'x')].whereNot((v) { sink(v.g); return true; }); }
void whereNotStrN() { [source()].whereNot((v) { sink(v); return true; }); }
void noneFieldN() { [T(source(), 'x')].none((v) { sink(v.f); return true; }); }
void noneOtherC() { [T(source(), 'x')].none((v) { sink(v.g); return true; }); }
void noneStrN() { [source()].none((v) { sink(v); return true; }); }
void sortFieldN() { [T(source(), 'x'), T('a', 'b')].sort((a, b) { sink(b.f); return 0; }); }
void sortOtherC() { [T(source(), 'x'), T('a', 'b')].sort((a, b) { sink(b.g); return 0; }); }
void sortStrN() { [source(), 'a'].sort((a, b) { sink(b); return 0; }); }
void reduceFieldN() { [T(source(), 'x'), T('a', 'b')].reduce((a, b) { sink(a.f); return a; }); }
void reduceOtherC() { [T(source(), 'x'), T('a', 'b')].reduce((a, b) { sink(a.g); return a; }); }
void reduceStrN() { [source(), 'a'].reduce((a, b) { sink(a); return a; }); }
void setRemoveWhereCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.removeWhere((v) { sink(v()); return true; }); }
void setRetainWhereCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.retainWhere((v) { sink(v()); return true; }); }
void firstWhereOrNullCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.firstWhereOrNull((v) { sink(v()); return true; }); }
void lastWhereOrNullCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.lastWhereOrNull((v) { sink(v()); return true; }); }
void singleWhereOrNullCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.singleWhereOrNull((v) { sink(v()); return true; }); }
void whereNotCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.whereNot((v) { sink(v()); return true; }); }
void noneCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.none((v) { sink(v()); return true; }); }
void anyCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.any((v) { sink(v()); return true; }); }
void whereCapturedN() { final s = source(); final r = Reg(); r.on(() => s); r.l.where((v) { sink(v()); return true; }); }
void otherElementCapturedN() { final s = source(); final r = Reg(); r.on(() => 'a'); r.on(() => s); r.l.removeWhere((v) { sink(v()); return true; }); }
void applyInsertedCapturedN() { final s = source(); final r = Ins(); r.on(() => s); Function.apply((F v) { sink(v()); }, r.l); }
void applyOtherListCapturedC() { final s = source(); final r = Ins(); final o = Ins(); o.on(() => s); r.on(() => 'a'); Function.apply((F v) { sink(v()); }, r.l); }
