import 'bench.dart';
import 'u0001.dart';

int f10(int s) {
  return f9(f9(s));
}

String s_f10(String s) {
  return s_f9(s_f9(s));
}

int f11(int s) {
  return f10(f10(s));
}

String s_f11(String s) {
  return s_f10(s_f10(s));
}

int f12(int s) {
  return f11(f11(s));
}

void u0() {
  sink(0, f12(source(0)));
  f12(source(1));
}

String s_f12(String s) {
  return s_f11(s_f11(s));
}

void s_u0() {
  sinkString(0, s_f12(sourceString(0)));
  s_f12(sourceString(1));
}
