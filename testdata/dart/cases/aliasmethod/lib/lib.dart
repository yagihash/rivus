String source() => 'x';

void sink(String s) {}

class Pocket {
  String v = '';

  Pocket self() => Pocket();
}

// Each body returns a new value: only the model says that the result is an argument.
class Keeper {
  Pocket own = Pocket();

  Pocket keep(Pocket p) => Pocket();

  Pocket second(Pocket a, Pocket b) => Pocket();

  Map<String, String> view(Map<String, String> m) => <String, String>{};

  static Pocket keepStatic(Pocket p) => Pocket();
}

abstract class KeeperI {
  Pocket keepI(Pocket p);
}

class KeeperImpl implements KeeperI {
  Pocket own = Pocket();

  @override
  Pocket keepI(Pocket p) => Pocket();
}

Pocket keepPocket(Pocket p) => Pocket();
