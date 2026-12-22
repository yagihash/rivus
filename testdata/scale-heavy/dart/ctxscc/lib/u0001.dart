import 'ctx.dart';
import 'u0000.dart';
import 'u0002.dart';

void f5(Ctx c, int n) {
  c.a0.addAll(c.a3);
  if (n > 0) {
    each(1, (_) => f6(c, n - 1));
    f0(c, n - 12);
  }
}

void f6(Ctx c, int n) {
  c.a3.addAll(c.a2);
  if (n > 0) {
    f7(c, n - 1);
    f0(c, n - 12);
  }
}

void f7(Ctx c, int n) {
  c.a2.addAll(c.a1);
  if (n > 0) {
    each(1, (_) => f8(c, n - 1));
    f0(c, n - 12);
  }
}

void f8(Ctx c, int n) {
  c.a1.addAll(c.a0);
  if (n > 0) {
    f9(c, n - 1);
    f0(c, n - 12);
  }
}

void f9(Ctx c, int n) {
  c.a4.addAll(c.w);
  if (n > 0) {
    each(1, (_) => f10(c, n - 1));
    f0(c, n - 12);
  }
}

void s_f5(S_Ctx c, int n) {
  c.a0.addAll(c.a3);
  if (n > 0) {
    s_each(1, (_) => s_f6(c, n - 1));
    s_f0(c, n - 12);
  }
}

void s_f6(S_Ctx c, int n) {
  c.a3.addAll(c.a2);
  if (n > 0) {
    s_f7(c, n - 1);
    s_f0(c, n - 12);
  }
}

void s_f7(S_Ctx c, int n) {
  c.a2.addAll(c.a1);
  if (n > 0) {
    s_each(1, (_) => s_f8(c, n - 1));
    s_f0(c, n - 12);
  }
}

void s_f8(S_Ctx c, int n) {
  c.a1.addAll(c.a0);
  if (n > 0) {
    s_f9(c, n - 1);
    s_f0(c, n - 12);
  }
}

void s_f9(S_Ctx c, int n) {
  c.a4.addAll(c.w);
  if (n > 0) {
    s_each(1, (_) => s_f10(c, n - 1));
    s_f0(c, n - 12);
  }
}
