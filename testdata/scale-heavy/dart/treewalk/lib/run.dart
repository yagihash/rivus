import 'u0000.dart';
import 'u0001.dart';
import 'u0002.dart';

const intSources = 8;
const stringSources = 8;

void run_int() {
  final k0 = K0();
  final k1 = K1();
  final k2 = K2();
  final k3 = K3();
  final k4 = K4();
  final k5 = K5();
  final k6 = K6();
  final k7 = K7();
  final k8 = K8();
  final k9 = K9(19);
  final k10 = K10();
  final k11 = K11(21);
  final parts = <Part>[
    k0,
    k1,
    k2,
    k3,
    k4,
    k5,
    k6,
    k7,
    k8,
    k9,
    k10,
    k11,
  ];
  k0.link(parts);
  k1.link(parts);
  k2.link(parts);
  k3.link(parts);
  k4.link(parts);
  k5.link(parts);
  k6.link(parts);
  k7.link(parts);
  k8.link(parts);
  k9.link(parts);
  k10.link(parts);
  k11.link(parts);
  parts[0].walk(0);
}

void run_string() {
  final k0 = S_K0();
  final k1 = S_K1();
  final k2 = S_K2();
  final k3 = S_K3();
  final k4 = S_K4();
  final k5 = S_K5();
  final k6 = S_K6();
  final k7 = S_K7();
  final k8 = S_K8();
  final k9 = S_K9('19');
  final k10 = S_K10();
  final k11 = S_K11('21');
  final parts = <S_Part>[
    k0,
    k1,
    k2,
    k3,
    k4,
    k5,
    k6,
    k7,
    k8,
    k9,
    k10,
    k11,
  ];
  k0.link(parts);
  k1.link(parts);
  k2.link(parts);
  k3.link(parts);
  k4.link(parts);
  k5.link(parts);
  k6.link(parts);
  k7.link(parts);
  k8.link(parts);
  k9.link(parts);
  k10.link(parts);
  k11.link(parts);
  parts[0].walk('');
}
