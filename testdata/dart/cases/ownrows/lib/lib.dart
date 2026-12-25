void sink(String s) {}

String take(String m) => m;

void caller() {
  sink(take('x'));
}
