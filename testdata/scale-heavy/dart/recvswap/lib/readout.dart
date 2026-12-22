import 'bench.dart';
import 'tree.dart';

void readout(Node n) {
  sink(0, n.s);
  sink(1, sum(n.l));
  sink(2, n.kids[1].s);
  n = n.kids[0];
  sink(3, n.s);
  sink(4, sum(n.l));
  sink(5, n.kids[1].s);
  n = n.kids[0];
  sink(6, n.s);
  sink(7, sum(n.l));
  sink(8, n.kids[1].s);
  n = n.kids[0];
  sink(9, n.s);
  sink(10, sum(n.l));
  sink(11, n.kids[1].s);
  n = n.kids[0];
  sink(12, n.s);
  sink(13, sum(n.l));
  sink(14, n.kids[1].s);
  n = n.kids[0];
  readout1(n);
}

void readout1(Node n) {
  sink(15, n.s);
  sink(16, sum(n.l));
  sink(17, n.kids[1].s);
  n = n.kids[0];
  sink(18, n.s);
  sink(19, sum(n.l));
  sink(20, n.kids[1].s);
  n = n.kids[0];
  sink(21, n.s);
  sink(22, sum(n.l));
  sink(23, n.kids[1].s);
  n = n.kids[0];
  sink(24, n.s);
  sink(25, sum(n.l));
  sink(26, n.kids[1].s);
}

void s_readout(NodeS n) {
  sinkString(0, n.s);
  sinkString(1, s_sum(n.l));
  sinkString(2, n.kids[1].s);
  n = n.kids[0];
  sinkString(3, n.s);
  sinkString(4, s_sum(n.l));
  sinkString(5, n.kids[1].s);
  n = n.kids[0];
  sinkString(6, n.s);
  sinkString(7, s_sum(n.l));
  sinkString(8, n.kids[1].s);
  n = n.kids[0];
  sinkString(9, n.s);
  sinkString(10, s_sum(n.l));
  sinkString(11, n.kids[1].s);
  n = n.kids[0];
  sinkString(12, n.s);
  sinkString(13, s_sum(n.l));
  sinkString(14, n.kids[1].s);
  n = n.kids[0];
  s_readout1(n);
}

void s_readout1(NodeS n) {
  sinkString(15, n.s);
  sinkString(16, s_sum(n.l));
  sinkString(17, n.kids[1].s);
  n = n.kids[0];
  sinkString(18, n.s);
  sinkString(19, s_sum(n.l));
  sinkString(20, n.kids[1].s);
  n = n.kids[0];
  sinkString(21, n.s);
  sinkString(22, s_sum(n.l));
  sinkString(23, n.kids[1].s);
  n = n.kids[0];
  sinkString(24, n.s);
  sinkString(25, s_sum(n.l));
  sinkString(26, n.kids[1].s);
}
