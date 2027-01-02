// What a summary says of the parameters of a function ("b holds o") is applied to the operands of a call of a function value
// in the order of the parameters: the value that is called is not one of them. Read one operand off, b would be x and o b.
// A function whose name ends in F has a flow that is found; one that ends in C has none.
String source() => 'x';
void sink(Object o) {}

class N {
  String s = '';
  N? p;
}

void link(N x, N b, N o) {
  b.p = o;
}

class Holder {
  void Function(N, N, N) f;
  Holder(this.f);
}

class Linker {
  void link(N x, N b, N o) {
    b.p = o;
  }
}

N holding() => N()..p = N();

void variableF() {
  final f = link;
  final x = holding(), b = N(), o = N();
  f(x, b, o);
  b.p!.s = source();
  sink(o.s);
}

void variableC() {
  final f = link;
  final x = holding(), b = N(), o = N();
  f(x, b, o);
  x.p!.s = source();
  sink(b.s);
}

void parameterF(void Function(N, N, N) f) {
  final x = holding(), b = N(), o = N();
  f(x, b, o);
  b.p!.s = source();
  sink(o.s);
}

void parameterC(void Function(N, N, N) f) {
  final x = holding(), b = N(), o = N();
  f(x, b, o);
  x.p!.s = source();
  sink(b.s);
}

// (a function that a field holds is found in the cells only when the summary is applied, and what it says of its parameters
// is not asked there: only that nothing is read one operand off is checked)
void fieldC() {
  final h = Holder(link);
  final x = holding(), b = N(), o = N();
  h.f(x, b, o);
  x.p!.s = source();
  sink(b.s);
}

void tearOffF() {
  final f = Linker().link;
  final x = holding(), b = N(), o = N();
  f(x, b, o);
  b.p!.s = source();
  sink(o.s);
}

void tearOffC() {
  final f = Linker().link;
  final x = holding(), b = N(), o = N();
  f(x, b, o);
  x.p!.s = source();
  sink(b.s);
}

void literalF() {
  final x = holding(), b = N(), o = N();
  (N x, N b, N o) {
    b.p = o;
  }(x, b, o);
  b.p!.s = source();
  sink(o.s);
}

void literalC() {
  final x = holding(), b = N(), o = N();
  (N x, N b, N o) {
    b.p = o;
  }(x, b, o);
  x.p!.s = source();
  sink(b.s);
}

void capturedF() {
  var seen = 0;
  final f = (N x, N b, N o) {
    b.p = o;
    seen++;
  };
  final x = holding(), b = N(), o = N();
  f(x, b, o);
  b.p!.s = source();
  sink(o.s);
}

void capturedC() {
  var seen = 0;
  final f = (N x, N b, N o) {
    b.p = o;
    seen++;
  };
  final x = holding(), b = N(), o = N();
  f(x, b, o);
  x.p!.s = source();
  sink(b.s);
}

void main() {
  variableF();
  variableC();
  parameterF(link);
  parameterC(link);
  fieldC();
  tearOffF();
  tearOffC();
  literalF();
  literalC();
  capturedF();
  capturedC();
}
