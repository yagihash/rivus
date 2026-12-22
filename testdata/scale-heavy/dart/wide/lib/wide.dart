class W0 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  int a4 = 0;
  int a5 = 0;
  int a6 = 0;
  int a7 = 0;
  W1 next = W1();
}

class W1 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  int a4 = 0;
  int a5 = 0;
  int a6 = 0;
  int a7 = 0;
  W2 next = W2();
}

class W2 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  int a4 = 0;
  int a5 = 0;
  int a6 = 0;
  int a7 = 0;
}

W0 new_wide() => W0();

W0 set_0(W0 w, int v) {
  w.a0 = v;
  return w;
}

int get_0(W0 w) => w.a0;

W0 set_1(W0 w, int v) {
  w.a1 = v;
  return w;
}

int get_1(W0 w) => w.a1;

W0 set_2(W0 w, int v) {
  w.a2 = v;
  return w;
}

int get_2(W0 w) => w.a2;

W0 set_3(W0 w, int v) {
  w.a3 = v;
  return w;
}

int get_3(W0 w) => w.a3;

W0 set_4(W0 w, int v) {
  w.a4 = v;
  return w;
}

int get_4(W0 w) => w.a4;

W0 set_5(W0 w, int v) {
  w.a5 = v;
  return w;
}

int get_5(W0 w) => w.a5;

W0 set_6(W0 w, int v) {
  w.a6 = v;
  return w;
}

int get_6(W0 w) => w.a6;

W0 set_7(W0 w, int v) {
  w.a7 = v;
  return w;
}

int get_7(W0 w) => w.a7;

W0 set_8(W0 w, int v) {
  w.next.a0 = v;
  return w;
}

int get_8(W0 w) => w.next.a0;

W0 set_9(W0 w, int v) {
  w.next.a1 = v;
  return w;
}

int get_9(W0 w) => w.next.a1;

W0 set_10(W0 w, int v) {
  w.next.a2 = v;
  return w;
}

int get_10(W0 w) => w.next.a2;

W0 set_11(W0 w, int v) {
  w.next.a3 = v;
  return w;
}

int get_11(W0 w) => w.next.a3;

W0 set_12(W0 w, int v) {
  w.next.a4 = v;
  return w;
}

int get_12(W0 w) => w.next.a4;

W0 set_13(W0 w, int v) {
  w.next.a5 = v;
  return w;
}

int get_13(W0 w) => w.next.a5;

W0 set_14(W0 w, int v) {
  w.next.a6 = v;
  return w;
}

int get_14(W0 w) => w.next.a6;

W0 set_15(W0 w, int v) {
  w.next.a7 = v;
  return w;
}

int get_15(W0 w) => w.next.a7;

W0 set_16(W0 w, int v) {
  w.next.next.a0 = v;
  return w;
}

int get_16(W0 w) => w.next.next.a0;

W0 set_17(W0 w, int v) {
  w.next.next.a1 = v;
  return w;
}

int get_17(W0 w) => w.next.next.a1;

W0 set_18(W0 w, int v) {
  w.next.next.a2 = v;
  return w;
}

int get_18(W0 w) => w.next.next.a2;

W0 set_19(W0 w, int v) {
  w.next.next.a3 = v;
  return w;
}

int get_19(W0 w) => w.next.next.a3;

W0 set_20(W0 w, int v) {
  w.next.next.a4 = v;
  return w;
}

int get_20(W0 w) => w.next.next.a4;

W0 set_21(W0 w, int v) {
  w.next.next.a5 = v;
  return w;
}

int get_21(W0 w) => w.next.next.a5;

W0 set_22(W0 w, int v) {
  w.next.next.a6 = v;
  return w;
}

int get_22(W0 w) => w.next.next.a6;

W0 set_23(W0 w, int v) {
  w.next.next.a7 = v;
  return w;
}

int get_23(W0 w) => w.next.next.a7;

W0 rebuild0(W0 w) {
  var w1 = w.next;
  var w2 = w1.next;
  var n2 = W2();
  n2.a0 = w2.a0;
  n2.a1 = w2.a1;
  n2.a2 = w2.a2;
  n2.a3 = w2.a3;
  n2.a4 = w2.a4;
  n2.a5 = w2.a5;
  n2.a6 = w2.a6;
  n2.a7 = w2.a7;
  var n1 = W1();
  n1.next = n2;
  n1.a0 = w1.a0;
  n1.a1 = w1.a1;
  n1.a2 = w1.a2;
  n1.a3 = w1.a3;
  n1.a4 = w1.a4;
  n1.a5 = w1.a5;
  n1.a6 = w1.a6;
  n1.a7 = w1.a7;
  var n0 = W0();
  n0.next = n1;
  n0.a0 = w.a0;
  n0.a1 = w.a1;
  n0.a2 = w.a2;
  n0.a3 = w.a3;
  n0.a4 = w.a4;
  n0.a5 = w.a5;
  n0.a6 = w.a6;
  n0.a7 = w.a7;
  return rebuild1(n0);
}

W0 rebuild1(W0 w) {
  var w1 = w.next;
  var w2 = w1.next;
  var n2 = W2();
  n2.a0 = w2.a0;
  n2.a1 = w2.a1;
  n2.a2 = w2.a2;
  n2.a3 = w2.a3;
  n2.a4 = w2.a4;
  n2.a5 = w2.a5;
  n2.a6 = w2.a6;
  n2.a7 = w2.a7;
  var n1 = W1();
  n1.next = n2;
  n1.a0 = w1.a0;
  n1.a1 = w1.a1;
  n1.a2 = w1.a2;
  n1.a3 = w1.a3;
  n1.a4 = w1.a4;
  n1.a5 = w1.a5;
  n1.a6 = w1.a6;
  n1.a7 = w1.a7;
  var n0 = W0();
  n0.next = n1;
  n0.a0 = w.a0;
  n0.a1 = w.a1;
  n0.a2 = w.a2;
  n0.a3 = w.a3;
  n0.a4 = w.a4;
  n0.a5 = w.a5;
  n0.a6 = w.a6;
  n0.a7 = w.a7;
  return n0;
}

W0 hop0(W0 w) => hop1(w);

W0 hop1(W0 w) => hop2(w);

W0 hop2(W0 w) => hop3(w);

W0 hop3(W0 w) => w;

class s_W0 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  String a4 = '';
  String a5 = '';
  String a6 = '';
  String a7 = '';
  s_W1 next = s_W1();
}

class s_W1 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  String a4 = '';
  String a5 = '';
  String a6 = '';
  String a7 = '';
  s_W2 next = s_W2();
}

class s_W2 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  String a4 = '';
  String a5 = '';
  String a6 = '';
  String a7 = '';
}

s_W0 s_new_wide() => s_W0();

s_W0 s_set_0(s_W0 w, String v) {
  w.a0 = v;
  return w;
}

String s_get_0(s_W0 w) => w.a0;

s_W0 s_set_1(s_W0 w, String v) {
  w.a1 = v;
  return w;
}

String s_get_1(s_W0 w) => w.a1;

s_W0 s_set_2(s_W0 w, String v) {
  w.a2 = v;
  return w;
}

String s_get_2(s_W0 w) => w.a2;

s_W0 s_set_3(s_W0 w, String v) {
  w.a3 = v;
  return w;
}

String s_get_3(s_W0 w) => w.a3;

s_W0 s_set_4(s_W0 w, String v) {
  w.a4 = v;
  return w;
}

String s_get_4(s_W0 w) => w.a4;

s_W0 s_set_5(s_W0 w, String v) {
  w.a5 = v;
  return w;
}

String s_get_5(s_W0 w) => w.a5;

s_W0 s_set_6(s_W0 w, String v) {
  w.a6 = v;
  return w;
}

String s_get_6(s_W0 w) => w.a6;

s_W0 s_set_7(s_W0 w, String v) {
  w.a7 = v;
  return w;
}

String s_get_7(s_W0 w) => w.a7;

s_W0 s_set_8(s_W0 w, String v) {
  w.next.a0 = v;
  return w;
}

String s_get_8(s_W0 w) => w.next.a0;

s_W0 s_set_9(s_W0 w, String v) {
  w.next.a1 = v;
  return w;
}

String s_get_9(s_W0 w) => w.next.a1;

s_W0 s_set_10(s_W0 w, String v) {
  w.next.a2 = v;
  return w;
}

String s_get_10(s_W0 w) => w.next.a2;

s_W0 s_set_11(s_W0 w, String v) {
  w.next.a3 = v;
  return w;
}

String s_get_11(s_W0 w) => w.next.a3;

s_W0 s_set_12(s_W0 w, String v) {
  w.next.a4 = v;
  return w;
}

String s_get_12(s_W0 w) => w.next.a4;

s_W0 s_set_13(s_W0 w, String v) {
  w.next.a5 = v;
  return w;
}

String s_get_13(s_W0 w) => w.next.a5;

s_W0 s_set_14(s_W0 w, String v) {
  w.next.a6 = v;
  return w;
}

String s_get_14(s_W0 w) => w.next.a6;

s_W0 s_set_15(s_W0 w, String v) {
  w.next.a7 = v;
  return w;
}

String s_get_15(s_W0 w) => w.next.a7;

s_W0 s_set_16(s_W0 w, String v) {
  w.next.next.a0 = v;
  return w;
}

String s_get_16(s_W0 w) => w.next.next.a0;

s_W0 s_set_17(s_W0 w, String v) {
  w.next.next.a1 = v;
  return w;
}

String s_get_17(s_W0 w) => w.next.next.a1;

s_W0 s_set_18(s_W0 w, String v) {
  w.next.next.a2 = v;
  return w;
}

String s_get_18(s_W0 w) => w.next.next.a2;

s_W0 s_set_19(s_W0 w, String v) {
  w.next.next.a3 = v;
  return w;
}

String s_get_19(s_W0 w) => w.next.next.a3;

s_W0 s_set_20(s_W0 w, String v) {
  w.next.next.a4 = v;
  return w;
}

String s_get_20(s_W0 w) => w.next.next.a4;

s_W0 s_set_21(s_W0 w, String v) {
  w.next.next.a5 = v;
  return w;
}

String s_get_21(s_W0 w) => w.next.next.a5;

s_W0 s_set_22(s_W0 w, String v) {
  w.next.next.a6 = v;
  return w;
}

String s_get_22(s_W0 w) => w.next.next.a6;

s_W0 s_set_23(s_W0 w, String v) {
  w.next.next.a7 = v;
  return w;
}

String s_get_23(s_W0 w) => w.next.next.a7;

s_W0 s_rebuild0(s_W0 w) {
  var w1 = w.next;
  var w2 = w1.next;
  var n2 = s_W2();
  n2.a0 = w2.a0;
  n2.a1 = w2.a1;
  n2.a2 = w2.a2;
  n2.a3 = w2.a3;
  n2.a4 = w2.a4;
  n2.a5 = w2.a5;
  n2.a6 = w2.a6;
  n2.a7 = w2.a7;
  var n1 = s_W1();
  n1.next = n2;
  n1.a0 = w1.a0;
  n1.a1 = w1.a1;
  n1.a2 = w1.a2;
  n1.a3 = w1.a3;
  n1.a4 = w1.a4;
  n1.a5 = w1.a5;
  n1.a6 = w1.a6;
  n1.a7 = w1.a7;
  var n0 = s_W0();
  n0.next = n1;
  n0.a0 = w.a0;
  n0.a1 = w.a1;
  n0.a2 = w.a2;
  n0.a3 = w.a3;
  n0.a4 = w.a4;
  n0.a5 = w.a5;
  n0.a6 = w.a6;
  n0.a7 = w.a7;
  return s_rebuild1(n0);
}

s_W0 s_rebuild1(s_W0 w) {
  var w1 = w.next;
  var w2 = w1.next;
  var n2 = s_W2();
  n2.a0 = w2.a0;
  n2.a1 = w2.a1;
  n2.a2 = w2.a2;
  n2.a3 = w2.a3;
  n2.a4 = w2.a4;
  n2.a5 = w2.a5;
  n2.a6 = w2.a6;
  n2.a7 = w2.a7;
  var n1 = s_W1();
  n1.next = n2;
  n1.a0 = w1.a0;
  n1.a1 = w1.a1;
  n1.a2 = w1.a2;
  n1.a3 = w1.a3;
  n1.a4 = w1.a4;
  n1.a5 = w1.a5;
  n1.a6 = w1.a6;
  n1.a7 = w1.a7;
  var n0 = s_W0();
  n0.next = n1;
  n0.a0 = w.a0;
  n0.a1 = w.a1;
  n0.a2 = w.a2;
  n0.a3 = w.a3;
  n0.a4 = w.a4;
  n0.a5 = w.a5;
  n0.a6 = w.a6;
  n0.a7 = w.a7;
  return n0;
}

s_W0 s_hop0(s_W0 w) => s_hop1(w);

s_W0 s_hop1(s_W0 w) => s_hop2(w);

s_W0 s_hop2(s_W0 w) => s_hop3(w);

s_W0 s_hop3(s_W0 w) => w;
