import 'bench.dart';
import 'wide.dart';
import 'wrap.dart';

void h10(W0 w) {
  sink(10, get_11(w));
}

void u10() {
  build0(h10)(set_10(new_wide(), source(10)));
}

void s_h10(s_W0 w) {
  sinkString(10, s_get_11(w));
}

void s_u10() {
  s_build0(s_h10)(s_set_10(s_new_wide(), sourceString(10)));
}

void h11(W0 w) {
  w = hop0(w);
  sink(11, get_11(w));
}

void u11() {
  cbuild0(h11)(set_11(new_wide(), source(11)));
}

void s_h11(s_W0 w) {
  w = s_hop0(w);
  sinkString(11, s_get_11(w));
}

void s_u11() {
  s_cbuild0(s_h11)(s_set_11(s_new_wide(), sourceString(11)));
}
