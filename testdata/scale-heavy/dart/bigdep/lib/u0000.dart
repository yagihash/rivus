import 'package:biglib/biglib.dart';
import 'bench.dart';

void u0() {
  sink(0, pass0(source(0)));
}

void s_u0() {
  sinkString(0, s_pass0(sourceString(0)));
}

void u1() {
  sink(1, store1(source(1)));
}

void s_u1() {
  sinkString(1, s_store1(sourceString(1)));
}

void u2() {
  void f(int v) { sink(2, v); }
  cb2(source(2), f);
}

void s_u2() {
  void f(String v) { sinkString(2, v); }
  s_cb2(sourceString(2), f);
}

void u3() {
  sink(3, drop3(source(3)));
}

void s_u3() {
  sinkString(3, s_drop3(sourceString(3)));
}

void u4() {
  sink(4, storeOther4(source(4)));
}

void s_u4() {
  sinkString(4, s_storeOther4(sourceString(4)));
}
