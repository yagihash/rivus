import 'hub.dart';

class Obj10 {
  late Obj10 next;
  int val = 0;
  int spare = 0;
}

void hook10(Hub h, Obj10 o) {
  h.add((int x) {
    o.next.next.next.val = x;
  });
}

class s_Obj10 {
  late s_Obj10 next;
  String val = '';
  String spare = '';
}

void s_hook10(s_Hub h, s_Obj10 o) {
  h.add((String x) {
    o.next.next.next.val = x;
  });
}

class Obj11 {
  late Obj11 next;
  int val = 0;
  int spare = 0;
}

void hook11(Hub h, Obj11 o) {
  h.add((int x) {
    o.next.next.next.val = x;
  });
}

class s_Obj11 {
  late s_Obj11 next;
  String val = '';
  String spare = '';
}

void s_hook11(s_Hub h, s_Obj11 o) {
  h.add((String x) {
    o.next.next.next.val = x;
  });
}
