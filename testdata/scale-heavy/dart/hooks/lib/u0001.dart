import 'hub.dart';

class Obj5 {
  late Obj5 next;
  int val = 0;
  int spare = 0;
}

void hook5(Hub h, Obj5 o) {
  h.add((int x) {
    o.next.next.next.val = x;
  });
}

class s_Obj5 {
  late s_Obj5 next;
  String val = '';
  String spare = '';
}

void s_hook5(s_Hub h, s_Obj5 o) {
  h.add((String x) {
    o.next.next.next.val = x;
  });
}

class Obj6 {
  late Obj6 next;
  int val = 0;
  int spare = 0;
}

void hook6(Hub h, Obj6 o) {
  h.add((int x) {
    o.next.next.next.val = x;
  });
}

class s_Obj6 {
  late s_Obj6 next;
  String val = '';
  String spare = '';
}

void s_hook6(s_Hub h, s_Obj6 o) {
  h.add((String x) {
    o.next.next.next.val = x;
  });
}

class Obj7 {
  late Obj7 next;
  int val = 0;
  int spare = 0;
}

void hook7(Hub h, Obj7 o) {
  h.add((int x) {
    o.next.next.next.val = x;
  });
}

class s_Obj7 {
  late s_Obj7 next;
  String val = '';
  String spare = '';
}

void s_hook7(s_Hub h, s_Obj7 o) {
  h.add((String x) {
    o.next.next.next.val = x;
  });
}

class Obj8 {
  late Obj8 next;
  int val = 0;
  int spare = 0;
}

void hook8(Hub h, Obj8 o) {
  h.add((int x) {
    o.next.next.next.val = x;
  });
}

class s_Obj8 {
  late s_Obj8 next;
  String val = '';
  String spare = '';
}

void s_hook8(s_Hub h, s_Obj8 o) {
  h.add((String x) {
    o.next.next.next.val = x;
  });
}

class Obj9 {
  late Obj9 next;
  int val = 0;
  int spare = 0;
}

void hook9(Hub h, Obj9 o) {
  h.add((int x) {
    o.next.next.next.val = x;
  });
}

class s_Obj9 {
  late s_Obj9 next;
  String val = '';
  String spare = '';
}

void s_hook9(s_Hub h, s_Obj9 o) {
  h.add((String x) {
    o.next.next.next.val = x;
  });
}
