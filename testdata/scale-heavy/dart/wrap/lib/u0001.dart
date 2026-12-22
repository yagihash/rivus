import 'bench.dart';
import 'wrap.dart';

void h5(int r) {
  sink(5, r);
}

void u5() {
  cbuild0(h5)(source(5));
}

void s_h5(String r) {
  sinkString(5, r);
}

void s_u5() {
  s_cbuild0(s_h5)(sourceString(5));
}

void h6(int r) {
  sink(6, r);
}

void u6() {
  build0(h6)(source(6));
}

void s_h6(String r) {
  sinkString(6, r);
}

void s_u6() {
  s_build0(s_h6)(sourceString(6));
}

void h7(int r) {
  sink(7, 1);
}

void u7() {
  build0(h7)(source(7));
}

void s_h7(String r) {
  sinkString(7, 'a');
}

void s_u7() {
  s_build0(s_h7)(sourceString(7));
}

void h8(int r) {
  sink(8, r);
}

void u8() {
  cbuild0(h8)(source(8));
}

void s_h8(String r) {
  sinkString(8, r);
}

void s_u8() {
  s_cbuild0(s_h8)(sourceString(8));
}

void h9(int r) {
  sink(9, r);
}

void u9() {
  build0(h9)(source(9));
}

void s_h9(String r) {
  sinkString(9, r);
}

void s_u9() {
  s_build0(s_h9)(sourceString(9));
}
