import 'bench.dart';
import 'wide.dart';

void u0() {
  var v = source(0);
  var w = set_0(new_wide(), v);
  w = set_1(w, v);
  w = set_2(w, v);
  w = rebuild0(w);
  w = hop0(w);
  sink(0, get_0(w));
  sink(1, get_3(w));
}

void s_u0() {
  var v = sourceString(0);
  var w = s_set_0(s_new_wide(), v);
  w = s_set_1(w, v);
  w = s_set_2(w, v);
  w = s_rebuild0(w);
  w = s_hop0(w);
  sinkString(0, s_get_0(w));
  sinkString(1, s_get_3(w));
}

void u1() {
  var v = source(1);
  var w = set_1(new_wide(), v);
  w = set_2(w, v);
  w = set_3(w, v);
  w = rebuild0(w);
  w = hop0(w);
  sink(2, get_1(w));
  sink(3, get_4(w));
}

void s_u1() {
  var v = sourceString(1);
  var w = s_set_1(s_new_wide(), v);
  w = s_set_2(w, v);
  w = s_set_3(w, v);
  w = s_rebuild0(w);
  w = s_hop0(w);
  sinkString(2, s_get_1(w));
  sinkString(3, s_get_4(w));
}

void u2() {
  var v = source(2);
  var w = set_2(new_wide(), v);
  w = set_3(w, v);
  w = set_4(w, v);
  w = rebuild0(w);
  w = hop0(w);
  sink(4, get_2(w));
  sink(5, get_5(w));
}

void s_u2() {
  var v = sourceString(2);
  var w = s_set_2(s_new_wide(), v);
  w = s_set_3(w, v);
  w = s_set_4(w, v);
  w = s_rebuild0(w);
  w = s_hop0(w);
  sinkString(4, s_get_2(w));
  sinkString(5, s_get_5(w));
}

void u3() {
  var v = source(3);
  var w = set_3(new_wide(), v);
  w = set_4(w, v);
  w = set_5(w, v);
  w = rebuild0(w);
  w = hop0(w);
  sink(6, get_3(w));
  sink(7, get_6(w));
}

void s_u3() {
  var v = sourceString(3);
  var w = s_set_3(s_new_wide(), v);
  w = s_set_4(w, v);
  w = s_set_5(w, v);
  w = s_rebuild0(w);
  w = s_hop0(w);
  sinkString(6, s_get_3(w));
  sinkString(7, s_get_6(w));
}

void u4() {
  var v = source(4);
  var w = set_4(new_wide(), v);
  w = set_5(w, v);
  w = set_6(w, v);
  w = rebuild0(w);
  w = hop0(w);
  sink(8, get_4(w));
  sink(9, get_7(w));
}

void s_u4() {
  var v = sourceString(4);
  var w = s_set_4(s_new_wide(), v);
  w = s_set_5(w, v);
  w = s_set_6(w, v);
  w = s_rebuild0(w);
  w = s_hop0(w);
  sinkString(8, s_get_4(w));
  sinkString(9, s_get_7(w));
}
