// A caller that the extractor cannot read passes B: its call is nowhere in the IR, and the flow to B must stay.
import 'lib.dart';

abstract class Out {
  void put(String s);
}

class A implements Out {
  @override
  void put(String s) {
    sink(s);
  }
}

class B implements Out {
  @override
  void put(String s) {
    sink(s);
  }
}

class X {
  Out out;
  X(this.out);
}

void run() {
  X(B()).out.put('k');
  _skippedF(X(A()));
  _brokenCaller();
}

void _skippedF(X x) {
  x.out.put(source());
}

void _brokenCaller() {
  _skippedF(X(B()));
}
