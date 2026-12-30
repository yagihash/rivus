// A record that an index reads (`t[i]`): the cells of the keys are for what a loop reads (taint/keyedelem.go), and a read at an
// index is left as it is. The fixture has these reads only, so that nothing else gives up the cells of their type.
// (cmd/rivus/dart_keyedelem_test.go)
import 'lib.dart';

class Holder {
  final List<(String, String)> t;
  Holder(String v) : t = [('a', v)];
}

void fieldF(Holder h) {
  for (var i = 0; i < h.t.length; i++) {
    final e = h.t[i];
    if (e.$1 == 'a') sink(e.$2);
  }
}

void fieldRun() {
  fieldF(Holder(source()));
}

void indexParamF(List<(String, String)> t, int i) {
  final e = t[i];
  if (e.$1 == 'a') sink(e.$2);
}

void indexParamRun() {
  indexParamF([('a', source())], 0);
}
