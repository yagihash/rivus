// One function that calls the function value it is given (`apply`), reached by callers at different depths: directly, through
// one wrapper, through two. The analysis of `apply` with the closure that a caller gives it is made for each depth
// (internal/taint/funcspec.go), and what one caller finds must not depend on which caller made the analysis first. A function
// whose name ends in F has a flow; one that ends in C has none.

String source() => 'tainted';
void sink(String s) {}

String apply(String Function() f) => f();
String viaOne(String Function() f) => apply(f);
String viaTwo(String Function() f) => viaOne(f);

void depth0F() {
  final x = source();
  sink(apply(() => x));
}

void depth1F() {
  final x = source();
  sink(viaOne(() => x));
}

void depth2F() {
  final x = source();
  sink(viaTwo(() => x));
}

void depth0C() {
  sink(apply(() => 'fixed'));
}

void depth1C() {
  sink(viaOne(() => 'fixed'));
}

void depth2C() {
  sink(viaTwo(() => 'fixed'));
}
