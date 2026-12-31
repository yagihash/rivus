// Values of different kinds in one container are told apart by the constant in their kind field (taint/kindtag.go). Every
// shape that gives a class up has a class of its own, as a class is given up as a whole. A function whose name ends in F
// has a flow that must be found, and one that ends in C has none. (internal/taint/dartkindtag_test.go)
import 'lib.dart';

class Frame {
  final int kind;
  final String text;
  Frame(this.kind, this.text);
}

class Conn {
  final List<Frame> _in = [];
  int _pos = 0;
  void push(Frame f) {
    _in.add(f);
  }

  Frame read() {
    if (_pos >= _in.length) {
      return Frame(-1, '');
    }
    return _in[_pos++];
  }
}

Conn wire() {
  final c = Conn();
  c.push(Frame(1, source()));
  c.push(Frame(2, 'x'));
  return c;
}

void queueC() {
  final f = wire().read();
  if (f.kind == 2) {
    sink(f.text);
  }
}

void queueF() {
  final f = wire().read();
  if (f.kind == 1) {
    sink(f.text);
  }
}

// the loop that reads the frames back, one after the other
void loopC() {
  final c = wire();
  var f = c.read();
  while (f.kind >= 0) {
    switch (f.kind) {
      case 1:
        break;
      case 2:
        sink(f.text);
    }
    f = c.read();
  }
}

void loopF() {
  final c = wire();
  var f = c.read();
  while (f.kind >= 0) {
    switch (f.kind) {
      case 1:
        sink(f.text);
      case 2:
        break;
    }
    f = c.read();
  }
}

// outside a branch every kind is read
void outsideF() {
  final f = wire().read();
  sink(f.text);
}

// the else of the comparison is not narrowed
void elseF() {
  final f = wire().read();
  if (f.kind == 2) return;
  sink(f.text);
}

// a kind that is not a constant has no tag
void runtimeKindF(int k) {
  final f = Frame(k, source());
  if (f.kind == 2) sink(f.text);
}

// a kind that the field is compared with nowhere has no tag
void uncomparedF() {
  final f = makeFrame(7, source());
  if (f.kind == 2) sink(f.text);
}

Frame makeFrame(int k, String t) => Frame(k, t);

void passedKindC() {
  final f = makeFrame(1, source());
  if (f.kind == 2) sink(f.text);
}

void passedKindF() {
  final f = makeFrame(1, source());
  if (f.kind == 1) sink(f.text);
}

// read through a wider type: a dynamic value and a pattern on an Object
void dynamicF() {
  final dynamic d = wire().read();
  sink(d.text);
}

void patternF() {
  final Object o = wire().read();
  if (o case Frame(kind: 1, text: var t)) {
    sink(t);
  }
}

// a getter reads the field of every kind
class Got {
  final int kind;
  final String text;
  Got(this.kind, this.text);
  String get body => text;
}

void getterF() {
  final g = Got(1, source());
  if (g.kind == 1) sink(g.body);
  if (g.kind == 2) {}
}

// a String kind
class Named {
  final String kind;
  final String text;
  Named(this.kind, this.text);
}

void stringKindC() {
  final es = [Named('a', source()), Named('b', 'x')];
  for (final e in es) {
    if (e.kind == 'a') {}
    if (e.kind == 'b') sink(e.text);
  }
}

void stringKindF() {
  final es = [Named('a', source()), Named('b', 'x')];
  for (final e in es) {
    if (e.kind == 'a') sink(e.text);
    if (e.kind == 'b') {}
  }
}

// named arguments, and a default that the call leaves out
class Msg {
  final int kind;
  final String text;
  Msg({this.kind = 1, this.text = ''});
  factory Msg.second(String t) => Msg(kind: 2, text: t);
}

void namedC() {
  final m = Msg(text: source(), kind: 1);
  if (m.kind == 2) sink(m.text);
}

void namedF() {
  final m = Msg(text: source(), kind: 2);
  if (m.kind == 2) sink(m.text);
}

void defaultKindF() {
  final m = Msg(text: source());
  if (m.kind == 1) sink(m.text);
}

void factoryC() {
  final m = Msg.second(source());
  if (m.kind == 1) sink(m.text);
}

void factoryF() {
  final m = Msg.second(source());
  if (m.kind == 2) sink(m.text);
}

// a copy that changes the kind
class Copied {
  final int kind;
  final String text;
  Copied({required this.kind, required this.text});
  Copied copyWith({int? kind}) => Copied(kind: kind ?? this.kind, text: text);
}

void copyWithF() {
  final a = Copied(kind: 1, text: source());
  final b = a.copyWith(kind: 2);
  if (b.kind == 2) sink(b.text);
  if (b.kind == 1) {}
}

// a field written after the object is made gives the class up
class Late {
  late int kind;
  final String text;
  Late(this.text);
}

void lateF() {
  final l = Late(source());
  l.kind = 1;
  l.kind = 2;
  if (l.kind == 2) sink(l.text);
  if (l.kind == 1) {}
}

class Changed {
  int kind;
  final String text;
  Changed(this.kind, this.text);
}

void changedF() {
  final c = Changed(1, source());
  c.kind = 2;
  if (c.kind == 2) sink(c.text);
  if (c.kind == 1) {}
}

class InBody {
  int kind;
  final String text;
  InBody(this.kind, this.text) {
    kind = kind + 1;
  }
}

void inBodyF() {
  final c = InBody(1, source());
  if (c.kind == 2) sink(c.text);
  if (c.kind == 1) {}
}

class ByDynamic {
  int mode;
  final String text;
  ByDynamic(this.mode, this.text);
}

void bump(dynamic d) {
  d.mode = 2;
}

void byDynamicF() {
  final c = ByDynamic(1, source());
  bump(c);
  if (c.mode == 2) sink(c.text);
  if (c.mode == 1) {}
}

// the text written later has no tag, and every read sees it
class Rewritten {
  final int kind;
  String text = '';
  Rewritten(this.kind);
}

void rewrittenF() {
  final r = Rewritten(1);
  r.text = source();
  if (r.kind == 1) sink(r.text);
  if (r.kind == 2) {}
}

// a class that another one extends is given up: the field may be a getter there
class Base {
  final int kind;
  final String text;
  Base(this.kind, this.text);
}

class Sub extends Base {
  @override
  final int kind;
  Sub(String t)
    : kind = 2,
      super(1, t);
}

void subclassF() {
  final Base b = Sub(source());
  if (b.kind == 2) sink(b.text);
  if (b.kind == 1) {}
}

// a value of an enum is no constant: the class has no tags
enum Sort { first, second }

class Sorted {
  final Sort kind;
  final String text;
  Sorted(this.kind, this.text);
}

void enumF() {
  final s = Sorted(Sort.first, source());
  if (s.kind == Sort.first) sink(s.text);
  if (s.kind == Sort.second) {}
}

// `late final` is set once, by whoever comes first: a dynamic value too
class LateFinal {
  late final int kind;
  final String text;
  LateFinal(this.text);
}

void setKind(dynamic d) {
  d.kind = 2;
}

void lateFinalF() {
  final l = LateFinal(source());
  setKind(l);
  if (l.kind == 2) sink(l.text);
  if (l.kind == 1) {}
}

// A record literal is made into a local of type dynamic and the cell of a reassigned captured variable into one of no type:
// neither is a class, so a read through dynamic or Object (dynamicF, nestF) still has every tag.
(int, int) pair() => (1, 2);

int cell() {
  var n = 0;
  final g = () {
    n++;
  };
  g();
  return n;
}

class Holder {
  final Object f;
  Holder(this.f);
}

void nestF() {
  final Object h = Holder(wire().read());
  if (h case Holder(f: Frame(kind: 1, text: var t))) {
    sink(t);
  }
}
