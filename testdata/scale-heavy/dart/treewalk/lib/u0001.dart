import 'bench.dart';
import 'u0000.dart';

class K5 extends Part {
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
    var r = x + 15;
    sink(5, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[11];
    parent = parts[2];
  }
}

class K6 extends Part {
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
    var r = x + source(3);
    sink(6, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[2];
  }
}

class K7 extends Part {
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
    var r = x + 17;
    sink(7, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[3];
  }
}

class K8 extends Part {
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
    var r = x + source(4);
    sink(8, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[3];
  }
}

class K9 extends Part {
  Part? left;
  Part? right;
  Part? parent;
  bool done = false;
  int spare = 0;
  final int own;

  K9(this.own);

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
    spare = source(5);
    var r = x + 19;
    sink(9, own);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[4];
  }
}

class S_K5 extends S_Part {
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
    var r = x + '15';
    sinkString(5, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[11];
    parent = parts[2];
  }
}

class S_K6 extends S_Part {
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
    var r = x + sourceString(3);
    sinkString(6, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[2];
  }
}

class S_K7 extends S_Part {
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
    var r = x + '17';
    sinkString(7, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[3];
  }
}

class S_K8 extends S_Part {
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
    var r = x + sourceString(4);
    sinkString(8, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[3];
  }
}

class S_K9 extends S_Part {
  S_Part? left;
  S_Part? right;
  S_Part? parent;
  bool done = false;
  String spare = '';
  final String own;

  S_K9(this.own);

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
    spare = sourceString(5);
    var r = x + '19';
    sinkString(9, own);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[4];
  }
}
