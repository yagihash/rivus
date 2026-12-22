import 'bench.dart';
import 'wrap.dart';

void h0(int r) {
  sink(0, r);
}

void u0() {
  build0(h0)(source(0));
}

void s_h0(String r) {
  sinkString(0, r);
}

void s_u0() {
  s_build0(s_h0)(sourceString(0));
}

void h1(int r) {
  sink(1, 1);
}

void u1() {
  build0(h1)(source(1));
}

void s_h1(String r) {
  sinkString(1, 'a');
}

void s_u1() {
  s_build0(s_h1)(sourceString(1));
}

void h2(int r) {
  sink(2, r);
}

void u2() {
  cbuild0(h2)(source(2));
}

void s_h2(String r) {
  sinkString(2, r);
}

void s_u2() {
  s_cbuild0(s_h2)(sourceString(2));
}

void h3(int r) {
  sink(3, r);
}

void u3() {
  build0(h3)(source(3));
}

void s_h3(String r) {
  sinkString(3, r);
}

void s_u3() {
  s_build0(s_h3)(sourceString(3));
}

void h4(int r) {
  sink(4, 1);
}

void u4() {
  build0(h4)(source(4));
}

void s_h4(String r) {
  sinkString(4, 'a');
}

void s_u4() {
  s_build0(s_h4)(sourceString(4));
}
