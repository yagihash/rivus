import 'package:biglib/biglib.dart';
import 'bench.dart';

void u5() {
  void f(int v) { sink(5, v); }
  cbConst5(source(5), f);
}

void s_u5() {
  void f(String v) { sinkString(5, v); }
  s_cbConst5(sourceString(5), f);
}
