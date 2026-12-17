// A key that is a parameter of a Dart function (the key of a map or an index) is not analysed again for each constant that a caller gives
// it: the value goes to any element, so a chain of calls that passes the key on costs as many analyses as it has functions, not as the
// square of that. mapN and idxN are chains of 12 functions; each gives the next one its own key and a constant of its own, and the
// entry calls each chain with two constants. The sink is in map11 and idx11 (the last function of each chain), and the test looks for the findings there.
// (cmd/rivus/dart_keyargs_test.go; the scale watch of main catches the same on a large chain)
import 'lib.dart';

void map0(Map<String, String> c, String k, String v) { c[k] = v; map1(c, k, v); map1(c, 'c0', v); }
void map1(Map<String, String> c, String k, String v) { c[k] = v; map2(c, k, v); map2(c, 'c1', v); }
void map2(Map<String, String> c, String k, String v) { c[k] = v; map3(c, k, v); map3(c, 'c2', v); }
void map3(Map<String, String> c, String k, String v) { c[k] = v; map4(c, k, v); map4(c, 'c3', v); }
void map4(Map<String, String> c, String k, String v) { c[k] = v; map5(c, k, v); map5(c, 'c4', v); }
void map5(Map<String, String> c, String k, String v) { c[k] = v; map6(c, k, v); map6(c, 'c5', v); }
void map6(Map<String, String> c, String k, String v) { c[k] = v; map7(c, k, v); map7(c, 'c6', v); }
void map7(Map<String, String> c, String k, String v) { c[k] = v; map8(c, k, v); map8(c, 'c7', v); }
void map8(Map<String, String> c, String k, String v) { c[k] = v; map9(c, k, v); map9(c, 'c8', v); }
void map9(Map<String, String> c, String k, String v) { c[k] = v; map10(c, k, v); map10(c, 'c9', v); }
void map10(Map<String, String> c, String k, String v) { c[k] = v; map11(c, k, v); map11(c, 'c10', v); }
void map11(Map<String, String> c, String k, String v) { c[k] = v; sink(c[k]); }

void idx0(List<String> c, int k, String v) { c[k] = v; idx1(c, k, v); idx1(c, 0, v); }
void idx1(List<String> c, int k, String v) { c[k] = v; idx2(c, k, v); idx2(c, 1, v); }
void idx2(List<String> c, int k, String v) { c[k] = v; idx3(c, k, v); idx3(c, 2, v); }
void idx3(List<String> c, int k, String v) { c[k] = v; idx4(c, k, v); idx4(c, 3, v); }
void idx4(List<String> c, int k, String v) { c[k] = v; idx5(c, k, v); idx5(c, 4, v); }
void idx5(List<String> c, int k, String v) { c[k] = v; idx6(c, k, v); idx6(c, 5, v); }
void idx6(List<String> c, int k, String v) { c[k] = v; idx7(c, k, v); idx7(c, 6, v); }
void idx7(List<String> c, int k, String v) { c[k] = v; idx8(c, k, v); idx8(c, 7, v); }
void idx8(List<String> c, int k, String v) { c[k] = v; idx9(c, k, v); idx9(c, 8, v); }
void idx9(List<String> c, int k, String v) { c[k] = v; idx10(c, k, v); idx10(c, 9, v); }
void idx10(List<String> c, int k, String v) { c[k] = v; idx11(c, k, v); idx11(c, 10, v); }
void idx11(List<String> c, int k, String v) { c[k] = v; sink(c[k]); }

void entryMapF() {
  final c = <String, String>{};
  map0(c, 'a', source());
  map0(c, 'b', 'x');
}

void entryIdxF() {
  final c = <String>['x', 'y'];
  idx0(c, 0, source());
  idx0(c, 1, 'x');
}
