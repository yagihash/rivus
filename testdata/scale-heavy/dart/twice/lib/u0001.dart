import 'u0000.dart';

int f5(int s) {
  return f4(f4(s));
}

String s_f5(String s) {
  return s_f4(s_f4(s));
}

int f6(int s) {
  return f5(f5(s));
}

String s_f6(String s) {
  return s_f5(s_f5(s));
}

int f7(int s) {
  return f6(f6(s));
}

String s_f7(String s) {
  return s_f6(s_f6(s));
}

int f8(int s) {
  return f7(f7(s));
}

String s_f8(String s) {
  return s_f7(s_f7(s));
}

int f9(int s) {
  return f8(f8(s));
}

String s_f9(String s) {
  return s_f8(s_f8(s));
}
