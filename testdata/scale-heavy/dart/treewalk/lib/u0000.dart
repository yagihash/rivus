import 'bench.dart';

abstract class Part {
  void each(void Function(Part) f);
  int walk(int x);
}

class K0 extends Part {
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
    var r = x + source(0);
    sink(0, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[1];
    right = parts[2];
  }
}

class K1 extends Part {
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
    var r = x + 11;
    sink(1, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[3];
    right = parts[4];
    parent = parts[0];
  }
}

class K2 extends Part {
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
    var r = x + source(1);
    sink(2, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[5];
    right = parts[6];
    parent = parts[0];
  }
}

class K3 extends Part {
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
    var r = x + 13;
    sink(3, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[7];
    right = parts[8];
    parent = parts[1];
  }
}

class K4 extends Part {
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
    var r = x + source(2);
    sink(4, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[9];
    right = parts[10];
    parent = parts[1];
  }
}

abstract class S_Part {
  void each(void Function(S_Part) f);
  String walk(String x);
}

class S_K0 extends S_Part {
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
    var r = x + sourceString(0);
    sinkString(0, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[1];
    right = parts[2];
  }
}

class S_K1 extends S_Part {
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
    var r = x + '11';
    sinkString(1, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[3];
    right = parts[4];
    parent = parts[0];
  }
}

class S_K2 extends S_Part {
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
    var r = x + sourceString(1);
    sinkString(2, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[5];
    right = parts[6];
    parent = parts[0];
  }
}

class S_K3 extends S_Part {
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
    var r = x + '13';
    sinkString(3, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[7];
    right = parts[8];
    parent = parts[1];
  }
}

class S_K4 extends S_Part {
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
    var r = x + sourceString(2);
    sinkString(4, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[9];
    right = parts[10];
    parent = parts[1];
  }
}
