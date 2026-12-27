// A sink with a condition on the type of an argument, written by a user. A function whose name ends in F has a
// finding, Q none.
String source() => '';
int sourceInt() => 0;

void where(Object? query) {}

// the declared type of the variable hides the String: the value has to be followed back
void stringF() {
  Object? query = "name = '${source()}'";
  where(query);
}

void intQ() {
  where(sourceInt());
}
