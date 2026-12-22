import 'ctx.dart';
import 'u0000.dart';

void f10(Ctx c, int n) {
  c.a7.addAll(c.a6);
  if (n > 0) {
    f11(c, n - 1);
    f0(c, n - 12);
  }
}

void f11(Ctx c, int n) {
  c.a6.addAll(c.a5);
  if (n > 0) {
    each(1, (_) => f0(c, n - 1));
    f0(c, n - 12);
  }
}

void s_f10(S_Ctx c, int n) {
  c.a7.addAll(c.a6);
  if (n > 0) {
    s_f11(c, n - 1);
    s_f0(c, n - 12);
  }
}

void s_f11(S_Ctx c, int n) {
  c.a6.addAll(c.a5);
  if (n > 0) {
    s_each(1, (_) => s_f0(c, n - 1));
    s_f0(c, n - 12);
  }
}
