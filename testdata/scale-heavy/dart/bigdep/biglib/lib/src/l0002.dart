import '../biglib.dart';

int storeOther4(int x) {
  final st = <int>[x];
  st.add(14);
  return st.last;
}

String s_storeOther4(String x) {
  final st = <String>[x];
  st.add('k4');
  return st.last;
}

void cbConst5(int x, void Function(int) f) {
  final st = <int>[x, 15];
  f(st[1]);
}

void s_cbConst5(String x, void Function(String) f) {
  final st = <String>[x, 'k5'];
  f(st[1]);
}
