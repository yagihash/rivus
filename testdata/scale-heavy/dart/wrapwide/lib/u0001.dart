import 'bench.dart';
import 'wide.dart';
import 'wrap.dart';

void h5(W0 w) {
  w = hop0(w);
  sink(5, get_5(w));
}

void u5() {
  cbuild0(h5)(set_5(new_wide(), source(5)));
}

void s_h5(s_W0 w) {
  w = s_hop0(w);
  sinkString(5, s_get_5(w));
}

void s_u5() {
  s_cbuild0(s_h5)(s_set_5(s_new_wide(), sourceString(5)));
}

void h6(W0 w) {
  w = hop0(w);
  sink(6, get_6(w));
}

void u6() {
  build0(h6)(set_6(new_wide(), source(6)));
}

void s_h6(s_W0 w) {
  w = s_hop0(w);
  sinkString(6, s_get_6(w));
}

void s_u6() {
  s_build0(s_h6)(s_set_6(s_new_wide(), sourceString(6)));
}

void h7(W0 w) {
  sink(7, get_8(w));
}

void u7() {
  build0(h7)(set_7(new_wide(), source(7)));
}

void s_h7(s_W0 w) {
  sinkString(7, s_get_8(w));
}

void s_u7() {
  s_build0(s_h7)(s_set_7(s_new_wide(), sourceString(7)));
}

void h8(W0 w) {
  w = hop0(w);
  sink(8, get_8(w));
}

void u8() {
  cbuild0(h8)(set_8(new_wide(), source(8)));
}

void s_h8(s_W0 w) {
  w = s_hop0(w);
  sinkString(8, s_get_8(w));
}

void s_u8() {
  s_cbuild0(s_h8)(s_set_8(s_new_wide(), sourceString(8)));
}

void h9(W0 w) {
  w = hop0(w);
  sink(9, get_9(w));
}

void u9() {
  build0(h9)(set_9(new_wide(), source(9)));
}

void s_h9(s_W0 w) {
  w = s_hop0(w);
  sinkString(9, s_get_9(w));
}

void s_u9() {
  s_build0(s_h9)(s_set_9(s_new_wide(), sourceString(9)));
}
