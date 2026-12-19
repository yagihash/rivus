String source() => 'x';
void sink(Object o) {}

typedef Handler = void Function(String);

void toSink(String s) {
  sink(s);
}

void toNothing(String s) {}

// Which handler comes back depends on the argument.
Handler pick(bool hot) {
  if (hot) {
    return toSink;
  }
  return toNothing;
}

void main() {
  final h = pick(true);
  final v = source();
  h(v); // call:pick
}
