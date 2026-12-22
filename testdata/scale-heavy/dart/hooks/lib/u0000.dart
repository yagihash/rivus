import 'hub.dart';

class Obj0 {
  late Obj0 next;
  int val = 0;
  int spare = 0;
}

void hook0(Hub h, Obj0 o) {
  h.add((int x) {
    o.next.next.next.val = x;
  });
}

class s_Obj0 {
  late s_Obj0 next;
  String val = '';
  String spare = '';
}

void s_hook0(s_Hub h, s_Obj0 o) {
  h.add((String x) {
    o.next.next.next.val = x;
  });
}

class Obj1 {
  late Obj1 next;
  int val = 0;
  int spare = 0;
}

void hook1(Hub h, Obj1 o) {
  h.add((int x) {
    o.next.next.next.val = x;
  });
}

class s_Obj1 {
  late s_Obj1 next;
  String val = '';
  String spare = '';
}

void s_hook1(s_Hub h, s_Obj1 o) {
  h.add((String x) {
    o.next.next.next.val = x;
  });
}

class Obj2 {
  late Obj2 next;
  int val = 0;
  int spare = 0;
}

void hook2(Hub h, Obj2 o) {
  h.add((int x) {
    o.next.next.next.val = x;
  });
}

class s_Obj2 {
  late s_Obj2 next;
  String val = '';
  String spare = '';
}

void s_hook2(s_Hub h, s_Obj2 o) {
  h.add((String x) {
    o.next.next.next.val = x;
  });
}

class Obj3 {
  late Obj3 next;
  int val = 0;
  int spare = 0;
}

void hook3(Hub h, Obj3 o) {
  h.add((int x) {
    o.next.next.next.val = x;
  });
}

class s_Obj3 {
  late s_Obj3 next;
  String val = '';
  String spare = '';
}

void s_hook3(s_Hub h, s_Obj3 o) {
  h.add((String x) {
    o.next.next.next.val = x;
  });
}

class Obj4 {
  late Obj4 next;
  int val = 0;
  int spare = 0;
}

void hook4(Hub h, Obj4 o) {
  h.add((int x) {
    o.next.next.next.val = x;
  });
}

class s_Obj4 {
  late s_Obj4 next;
  String val = '';
  String spare = '';
}

void s_hook4(s_Hub h, s_Obj4 o) {
  h.add((String x) {
    o.next.next.next.val = x;
  });
}
