// The calls of a function value whose static type is a function type: a function whose type is not a subtype of it cannot
// be the value (Dart's types are sound), so it is not a candidate. What has no type that says all it means stays.

typedef Op = int Function(int);

int inc(int x) => x + 1;
String name(String s) => s;
T same<T>(T x) => x;

class Box {
  String m(String s) => s;
}

bool pick() => DateTime.now().second.isEven;

// `name` flows to `o`, and is not an Op: the call reaches `inc` only.
void c_typed() {
  Object o = name;
  if (pick()) o = inc;
  if (o is Op) {
    final Op f = o;
    f(1);
  }
}

// A closure of another type is left out as a function of the library is.
void c_closure() {
  Object o = (String s) => s;
  if (pick()) o = inc;
  final Op f = o as Op;
  f(1);
}

// A generic function and an instance method are not left out: their type is not the one they are declared with.
void c_kept() {
  Object o = name;
  if (pick()) o = same<int>;
  if (pick()) o = Box().m;
  if (pick()) o = inc;
  final Op f = o as Op;
  f(1);
}

// A value of type Function says nothing: every function stays.
void c_untyped() {
  Function g = name;
  if (pick()) g = inc;
  g(1);
}

// Nothing that flowed is an Op: the value comes from what was not seen, and what was found stays.
void c_none() {
  Object o = name;
  final Op f = o as Op;
  f(1);
}

void main() {
  c_typed();
  c_closure();
  c_kept();
  c_untyped();
  c_none();
}
