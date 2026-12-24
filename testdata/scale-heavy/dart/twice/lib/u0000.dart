int f0(int s) {
  return s;
}

String s_f0(String s) {
  return s;
}

int f1(int s) {
  return f0(f0(s));
}

String s_f1(String s) {
  return s_f0(s_f0(s));
}

int f2(int s) {
  return f1(f1(s));
}

String s_f2(String s) {
  return s_f1(s_f1(s));
}

int f3(int s) {
  return f2(f2(s));
}

String s_f3(String s) {
  return s_f2(s_f2(s));
}

int f4(int s) {
  return f3(f3(s));
}

String s_f4(String s) {
  return s_f3(s_f3(s));
}
