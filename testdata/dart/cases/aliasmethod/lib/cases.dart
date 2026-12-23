// A function whose name ends in F has a flow, one that ends in C has none: the other side of the same write.
import 'lib.dart';

void methodArg0F() {
  final k = Keeper(), p = Pocket();
  k.keep(p).v = source();
  sink(p.v);
}

void methodArg0ReceiverC() {
  final k = Keeper(), p = Pocket();
  k.keep(p).v = source();
  sink(k.own.v);
}

void methodArg1F() {
  final k = Keeper(), a = Pocket(), b = Pocket();
  k.second(a, b).v = source();
  sink(b.v);
}

void methodArg1OtherC() {
  final k = Keeper(), a = Pocket(), b = Pocket();
  k.second(a, b).v = source();
  sink(a.v);
}

void functionF() {
  final p = Pocket();
  keepPocket(p).v = source();
  sink(p.v);
}

void receiverF() {
  final p = Pocket();
  p.self().v = source();
  sink(p.v);
}

void staticF() {
  final p = Pocket();
  Keeper.keepStatic(p).v = source();
  sink(p.v);
}

void interfaceF(KeeperI i) {
  final p = Pocket();
  i.keepI(p).v = source();
  sink(p.v);
}

void interfaceReceiverC(KeeperImpl k) {
  final KeeperI i = k;
  final p = Pocket();
  i.keepI(p).v = source();
  sink(k.own.v);
}

// A write through the result of a method's value never reaches the receiver that the value holds.
void tearOffReceiverC() {
  final k = Keeper(), p = Pocket();
  final keep = k.keep;
  keep(p).v = source();
  sink(k.own.v);
}

void valueCellsF() {
  final k = Keeper(), m = <String, String>{'a': ''};
  k.view(m)['a'] = source();
  sink(m['a']!);
}
