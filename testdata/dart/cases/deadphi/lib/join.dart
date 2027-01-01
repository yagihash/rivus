// A caller gives the constant that decides a branch, and what the branch picked is read after the arms have joined: the arm
// that the constant rules out is not read there. The cases are named after the function that has the source; the name ends in
// F (a finding) or C (none). (internal/taint/deadphi_test.go)
import 'lib.dart';

class Bag {
  final List<String> seen = [];
}

class Two {
  final Bag x = Bag();
  final Bag y = Bag();
}

// a switch expression picks the object
void expr(Two t, String f) {
  final a = switch (f) { 'x' => t.x, _ => t.y };
  sink(a.seen.join(','));
}

// a switch statement picks it
void stmt(Two t, String f) {
  var a = t.y;
  switch (f) {
    case 'x':
      a = t.x;
  }
  sink(a.seen.join(','));
}

// it picks a list
void list(Two t, String f) {
  final a = switch (f) { 'x' => t.x.seen, _ => t.y.seen };
  sink(a.join(','));
}

// one function picks and another reads
void show(Bag b) => sink(b.seen.join(','));

void hand(Two t, String f) => show(switch (f) { 'x' => t.x, _ => t.y });

// a string is picked
void text(String s, String f) {
  final a = switch (f) { 'x' => s, _ => 'k' };
  sink(a);
}

void exprOtherC() {
  final t = Two();
  t.x.seen.add(source());
  expr(t, 'y');
}

void exprSameF() {
  final t = Two();
  t.x.seen.add(source());
  expr(t, 'x');
}

void stmtOtherC() {
  final t = Two();
  t.x.seen.add(source());
  stmt(t, 'y');
}

void stmtSameF() {
  final t = Two();
  t.x.seen.add(source());
  stmt(t, 'x');
}

void listOtherC() {
  final t = Two();
  t.x.seen.add(source());
  list(t, 'y');
}

void listSameF() {
  final t = Two();
  t.y.seen.add(source());
  list(t, 'y');
}

void handOtherC() {
  final t = Two();
  t.x.seen.add(source());
  hand(t, 'y');
}

void handSameF() {
  final t = Two();
  t.x.seen.add(source());
  hand(t, 'x');
}

void textOtherC() => text(source(), 'y');

void textSameF() => text(source(), 'x');

// a value that is only known when the program runs takes both arms
void runtimeF(String f) {
  final t = Two();
  t.x.seen.add(source());
  expr(t, f);
}

// the back edge of a loop comes from a block that runs
void loop(Two t, String f, int n) {
  var a = t.y;
  for (var i = 0; i < n; i++) {
    sink(a.seen.join(','));
    if (f == 'x') {
      a = t.x;
    }
  }
}

void loopF() {
  final t = Two();
  t.x.seen.add(source());
  loop(t, 'x', 3);
}

// the edge of an exception comes from a block that runs
void caught(Two t, String f) {
  var a = t.y;
  try {
    if (f == 'x') {
      a = t.x;
    }
    int.parse(f);
  } catch (_) {
    sink(a.seen.join(','));
  }
}

void caughtF() {
  final t = Two();
  t.x.seen.add(source());
  caught(t, 'x');
}

void main(List<String> args) {
  exprOtherC();
  exprSameF();
  stmtOtherC();
  stmtSameF();
  listOtherC();
  listSameF();
  handOtherC();
  handSameF();
  textOtherC();
  textSameF();
  runtimeF(args.first);
  loopF();
  caughtF();
}
