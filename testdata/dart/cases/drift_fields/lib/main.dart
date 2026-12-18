// Function values held in fields, a top-level variable and lists, and called from there. The structure-only index and
// the analysis must read these calls the same way.
void t(String s) => print(s);
void a1() => t('a1');
void a2() => t('a2');
void a3() => t('a3');
void a4() => t('a4');
void a5() => t('a5');
void b1() => t('b1');
void b2() => t('b2');
void b3() => t('b3');
void b4() => t('b4');
void b5() => t('b5');

class F1 { final void Function() f = a1; }
class F2 { final void Function() f; F2(this.f); }
class F3 { late void Function() f; F3() { f = a3; } }
class F4 { final void Function() f; F4() : f = a4; }
class F5 { static void Function() s = a5; }
var topVar = b5;

void fields() {
  F1().f();
  F2(a2).f();
  F3().f();
  F4().f();
  F5.s();
  topVar();
}

void lists() {
  [b1].forEach((f) => f());
  for (final f in [b2]) {
    f();
  }
  [b3][0]();
  final xs = <void Function()>[b4];
  xs.first();
}

void main() {
  fields();
  lists();
}
