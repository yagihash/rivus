import 'tree.dart';
import 'u0000.dart';
import 'u0001.dart';
import 'u0002.dart';
import 'readout.dart';

const intSources = 10;
const stringSources = 10;

void run_int() {
  final spine = build(9);
  d0(spine);
  d1(spine);
  d2(spine);
  readout(spine[0]);
}

void run_string() {
  final spine = s_build(9);
  s_d0(spine);
  s_d1(spine);
  s_d2(spine);
  s_readout(spine[0]);
}
