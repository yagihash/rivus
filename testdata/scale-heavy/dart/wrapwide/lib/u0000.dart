import 'bench.dart';
import 'wide.dart';
import 'wrap.dart';

void h0(W0 w) {
  w = hop0(w);
  sink(0, get_0(w));
}

void u0() {
  build0(h0)(set_0(new_wide(), source(0)));
}

void s_h0(s_W0 w) {
  w = s_hop0(w);
  sinkString(0, s_get_0(w));
}

void s_u0() {
  s_build0(s_h0)(s_set_0(s_new_wide(), sourceString(0)));
}

void h1(W0 w) {
  sink(1, get_2(w));
}

void u1() {
  build0(h1)(set_1(new_wide(), source(1)));
}

void s_h1(s_W0 w) {
  sinkString(1, s_get_2(w));
}

void s_u1() {
  s_build0(s_h1)(s_set_1(s_new_wide(), sourceString(1)));
}

void h2(W0 w) {
  w = hop0(w);
  sink(2, get_2(w));
}

void u2() {
  cbuild0(h2)(set_2(new_wide(), source(2)));
}

void s_h2(s_W0 w) {
  w = s_hop0(w);
  sinkString(2, s_get_2(w));
}

void s_u2() {
  s_cbuild0(s_h2)(s_set_2(s_new_wide(), sourceString(2)));
}

void h3(W0 w) {
  w = hop0(w);
  sink(3, get_3(w));
}

void u3() {
  build0(h3)(set_3(new_wide(), source(3)));
}

void s_h3(s_W0 w) {
  w = s_hop0(w);
  sinkString(3, s_get_3(w));
}

void s_u3() {
  s_build0(s_h3)(s_set_3(s_new_wide(), sourceString(3)));
}

void h4(W0 w) {
  sink(4, get_5(w));
}

void u4() {
  build0(h4)(set_4(new_wide(), source(4)));
}

void s_h4(s_W0 w) {
  sinkString(4, s_get_5(w));
}

void s_u4() {
  s_build0(s_h4)(s_set_4(s_new_wide(), sourceString(4)));
}
