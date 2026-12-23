// Many closures, each capturing several variables, given to one function that calls them through a closure of its own:
// the cells of that function hold one symbolic element for each closure and captured variable, more than a cell keeps
// apart. A function whose name ends in F has a flow; one that ends in C has none.

String source() => 'tainted';
void sink(String s) {}

String run(String Function() body) {
  final g = () => body();
  return g();
}

void m0F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m1C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m2F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m3C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m4F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m5C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m6F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m7C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m8F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m9C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m10F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m11C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m12F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m13C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m14F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m15C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m16F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m17C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m18F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m19C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m20F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m21C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m22F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m23C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m24F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m25C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m26F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m27C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m28F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m29C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m30F() {
  final v0 = source();
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}

void m31C() {
  final v0 = 'a';
  final v1 = 'a';
  final v2 = 'a';
  final v3 = 'a';
  final v4 = 'a';
  final v5 = 'a';
  final v6 = 'a';
  final v7 = 'a';
  sink(run(() => v0 + v1 + v2 + v3 + v4 + v5 + v6 + v7));
}
