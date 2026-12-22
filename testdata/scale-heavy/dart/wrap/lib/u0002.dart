import 'bench.dart';
import 'wrap.dart';

void h10(int r) {
  sink(10, 1);
}

void u10() {
  build0(h10)(source(10));
}

void s_h10(String r) {
  sinkString(10, 'a');
}

void s_u10() {
  s_build0(s_h10)(sourceString(10));
}

void h11(int r) {
  sink(11, r);
}

void u11() {
  cbuild0(h11)(source(11));
}

void s_h11(String r) {
  sinkString(11, r);
}

void s_u11() {
  s_cbuild0(s_h11)(sourceString(11));
}
