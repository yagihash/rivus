// A call of an instance member of a class of the project that has one candidate (a closed world: Program.singleRootCandidate)
// is a direct call that carries closed_world; `rivus graph calls` says it is an "interface" call with one candidate.
class Greeter {
  String greet(String s) => 'hi $s';
}

// Two implementations: the call stays dynamic (two candidates).
abstract class Shape {
  int area();
}

class Square implements Shape {
  @override
  int area() => 4;
}

class Circle implements Shape {
  @override
  int area() => 3;
}

void main() {
  final g = Greeter();
  g.greet('x'); // single: interface, one candidate
  final List<Shape> shapes = [Square(), Circle()];
  for (final s in shapes) {
    s.area(); // two candidates
  }
}
