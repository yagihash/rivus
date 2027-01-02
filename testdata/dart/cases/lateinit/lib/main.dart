// A `late` initializer runs when the variable is first read, with what the program holds then. A function named ...F reads one
// after a tainted value was set (a flow), one named ...C does not.
import 'lib.dart';
import 'other.dart';

class Widget {
  final String text;
  Widget(this.text);
}

class State {
  Widget? widget;
  late final String title = widget!.text;
  late final String upper = widget!.text.toUpperCase();
  late final List<String> parts = [widget!.text];
}

class Held {
  String d = '';
  late String plain = d;
  late String viaThis = this.d;
  late String viaMethod = get();
  late final String Function() closure = () => this.d;
  late final String _private = d;
  String get() => d;
  String get private => _private;
}

class Base {
  String d = '';
  late final String inherited = d;
}

class Sub extends Base {}

mixin Mixed {
  String d = '';
  late final String mixed = d;
}

class WithMixed with Mixed {}

class WithOther with Other {}

abstract class Titled {
  String get title;
}

class Impl implements Titled {
  String d = '';
  @override
  late final String title = d;
}

class Dyn {
  String d = '';
  late final String dyn = d;
}

class Box {
  late final List<String> items = [];
  late final Map<String, String> byName = {};
}

class Effect {
  final String d;
  Effect(this.d);
  late final int n = () {
    sink(d);
    return 1;
  }();
}

class Assigned {
  late String value = 'a';
}

class Over {
  String d = '';
  late String copy = d;
}

String top = '';
late final String topLate = top;

class Static {
  static late final String s = top;
}

void stateF() {
  final s = State()..widget = Widget(source());
  sink(s.title);
}

void upperF() {
  final s = State()..widget = Widget(source());
  sink(s.upper);
}

void partsF() {
  final s = State()..widget = Widget(source());
  sink(s.parts[0]);
}

void plainF() {
  final h = Held()..d = source();
  sink(h.plain);
}

void viaThisF() {
  final h = Held()..d = source();
  sink(h.viaThis);
}

void viaMethodF() {
  final h = Held()..d = source();
  sink(h.viaMethod);
}

void closureF() {
  final h = Held()..d = source();
  sink(h.closure());
}

void privateF() {
  final h = Held()..d = source();
  sink(h.private);
}

void inheritedF() {
  final s = Sub()..d = source();
  sink(s.inherited);
}

void mixedF() {
  final w = WithMixed()..d = source();
  sink(w.mixed);
}

void otherMixedF() {
  final w = WithOther()..d = source();
  sink(w.otherMixed);
}

void readTitled(Titled t) {
  sink(t.title);
}

void titledF() {
  readTitled(Impl()..d = source());
}

void dynamicF() {
  dynamic d = Dyn()..d = source();
  sink(d.dyn);
}

void itemsF() {
  final b = Box();
  b.items.add(source());
  sink(b.items[0]);
}

void byNameF() {
  final b = Box();
  b.byName['k'] = source();
  sink(b.byName['k']);
}

void effectF() {
  Effect(source()).n;
}

void assignedF() {
  final a = Assigned()..value = source();
  sink(a.value);
}

void topLevelF() {
  top = source();
  sink(topLate);
}

void staticF() {
  top = source();
  sink(Static.s);
}

void sourceOverwrittenLocalC() {
  var d = source();
  d = 'a';
  late final String l = d;
  sink(l);
}

// (more than what runs: the engine reads a field in a function that is called as a getter does, whatever was stored over it)
void sourceOverwrittenFieldC() {
  final o = Over()..d = source();
  o.d = 'a';
  sink(o.copy);
}

void noInitializerF() {
  late String l;
  l = source();
  sink(l);
}

void localF() {
  var d = 'a';
  late final String l = d;
  d = source();
  sink(l);
}

void localCallF() {
  var d = 'a';
  late final String l = d.toLowerCase();
  d = source();
  sink(l);
}

void readInClosureF() {
  var d = 'a';
  late final String l = d;
  void read() => sink(l);
  d = source();
  read();
}

void readThroughAnotherF() {
  var d = 'a';
  late final String inner = d;
  late final String outer = inner + '.';
  final read = () => outer;
  d = source();
  sink(read());
}

void localElementF() {
  late final List<String> l = [];
  l.add(source());
  sink(l[0]);
}

void localSharedF() {
  late final List<String> shared = [];
  late final List<String> alias = shared;
  alias.add(source());
  sink(shared[0]);
}

void writtenByInitializerF() {
  var x = '';
  late final int n = (x = source()).length;
  n;
  sink(x);
}

void writtenByClosureInInitializerF() {
  var x = '';
  late final int n = () {
    x = source();
    return 1;
  }();
  n;
  sink(x);
}

void loopF() {
  for (var i = 0; i < 2; i++) {
    var d = source();
    late final String l = d;
    sink(l);
  }
}

// A read of a field that is set once gives the same value whenever it runs: the constructor runs it.
class Once {
  final List<String> d = [];
  final String fromParameter;
  late final List<String> alias = d;
  late String copy = fromParameter;
  late final String viaThis = this.fromParameter;
  late final List<String> made = [];
  Once(this.fromParameter);
}

class Varies {
  final String under = '';
  late final String copy = under;
}

class Overrides extends Varies {
  String d = '';
  @override
  String get under => d;
}

void onceAliasF() {
  final o = Once('');
  o.d.add(source());
  sink(o.alias[0]);
}

void onceParameterF() {
  sink(Once(source()).copy);
}

void onceThisF() {
  sink(Once(source()).viaThis);
}

void onceMadeF() {
  final o = Once('');
  o.made.add(source());
  sink(o.made[0]);
}

void overriddenF() {
  final o = Overrides()..d = source();
  sink(o.copy);
}
