// Calls with no model (the methods of Store have no implementation), some where data of the source stops and some where it
// does not (cmd/rivus/coverage_stopped_test.go).
String source() => 'x';
void sink(Object? s) {}

abstract class Store {
  void direct(String s);
  void oneDown(String s);
  bool flag(String s);
  String read(String s);
  void clean(String s);
}

void one(Store st, String s) {
  st.oneDown(s);
}

void run(Store st) {
  st.direct(source());
  st.direct(source());
  st.direct('constant');
  one(st, source());
  st.clean('constant');
  st.flag(source());
  sink(st.read(source()));
}
