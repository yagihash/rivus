/// A dependency: its bodies return b and lose a; the rows of rules.yaml say the opposite, so a finding tells which of
/// the two was used.
library;

String direct(String a, String b) => b;

class T {
  String method(String a, String b) => b;
}

String first(String a, String b) => b;

String second(String a, String b) => b;

class Doc {
  Doc(this.s);
  String s;
  String text() => s;
}

Doc parse(String s) => Doc(s);

String apply(String Function(String) f, String s) => f(s);

void put(List<String> to, String v) {
  to.add(v);
}
