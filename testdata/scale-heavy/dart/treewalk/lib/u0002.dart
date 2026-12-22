import 'bench.dart';
import 'u0000.dart';

class K10 extends Part {
  Part? left;
  Part? right;
  Part? parent;
  bool done = false;

  @override
  void each(void Function(Part) f) {
    if (left != null) {
      f(left!);
    }
    if (right != null) {
      f(right!);
    }
    if (parent != null) {
      f(parent!);
    }
  }

  @override
  int walk(int x) {
    if (done) {
      return x;
    }
    done = true;
    var r = x + source(6);
    sink(10, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[4];
  }
}

class K11 extends Part {
  Part? left;
  Part? right;
  Part? parent;
  bool done = false;
  int spare = 0;
  final int own;

  K11(this.own);

  @override
  void each(void Function(Part) f) {
    if (left != null) {
      f(left!);
    }
    if (right != null) {
      f(right!);
    }
    if (parent != null) {
      f(parent!);
    }
  }

  @override
  int walk(int x) {
    if (done) {
      return x;
    }
    done = true;
    spare = source(7);
    var r = x + 21;
    sink(11, own);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[5];
  }
}

class S_K10 extends S_Part {
  S_Part? left;
  S_Part? right;
  S_Part? parent;
  bool done = false;

  @override
  void each(void Function(S_Part) f) {
    if (left != null) {
      f(left!);
    }
    if (right != null) {
      f(right!);
    }
    if (parent != null) {
      f(parent!);
    }
  }

  @override
  String walk(String x) {
    if (done) {
      return x;
    }
    done = true;
    var r = x + sourceString(6);
    sinkString(10, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[4];
  }
}

class S_K11 extends S_Part {
  S_Part? left;
  S_Part? right;
  S_Part? parent;
  bool done = false;
  String spare = '';
  final String own;

  S_K11(this.own);

  @override
  void each(void Function(S_Part) f) {
    if (left != null) {
      f(left!);
    }
    if (right != null) {
      f(right!);
    }
    if (parent != null) {
      f(parent!);
    }
  }

  @override
  String walk(String x) {
    if (done) {
      return x;
    }
    done = true;
    spare = sourceString(7);
    var r = x + '21';
    sinkString(11, own);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[5];
  }
}
