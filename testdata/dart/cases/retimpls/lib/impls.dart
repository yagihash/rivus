// The interfaces of the cases, each with its implementations.
import 'lib.dart';

abstract interface class Two {
  Meta meta();
}

class Two1 implements Two {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Two2 implements Two {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

Two pickTwo(int i) => i == 1
    ? Two1()
    : Two2();

abstract interface class Three {
  Meta meta();
}

class Three1 implements Three {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Three2 implements Three {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Three3 implements Three {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

Three pickThree(int i) => i == 1
    ? Three1()
    : i == 2
    ? Three2()
    : Three3();

abstract interface class One {
  Meta meta();
}

class One1 implements One {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class One2 implements One {
  @override
  Meta meta() => Meta();
}

One pickOne(int i) => i == 1
    ? One1()
    : One2();

abstract interface class Fresh {
  Meta meta();
}

class Fresh1 implements Fresh {
  @override
  Meta meta() => Meta();
}

class Fresh2 implements Fresh {
  @override
  Meta meta() => Meta();
}

Fresh pickFresh(int i) => i == 1
    ? Fresh1()
    : Fresh2();

abstract interface class Eight {
  Meta meta();
}

class Eight1 implements Eight {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Eight2 implements Eight {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Eight3 implements Eight {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Eight4 implements Eight {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Eight5 implements Eight {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Eight6 implements Eight {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Eight7 implements Eight {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Eight8 implements Eight {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

Eight pickEight(int i) => i == 1
    ? Eight1()
    : i == 2
    ? Eight2()
    : i == 3
    ? Eight3()
    : i == 4
    ? Eight4()
    : i == 5
    ? Eight5()
    : i == 6
    ? Eight6()
    : i == 7
    ? Eight7()
    : Eight8();

abstract interface class Nine {
  Meta meta();
}

class Nine1 implements Nine {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Nine2 implements Nine {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Nine3 implements Nine {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Nine4 implements Nine {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Nine5 implements Nine {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Nine6 implements Nine {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Nine7 implements Nine {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Nine8 implements Nine {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Nine9 implements Nine {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

Nine pickNine(int i) => i == 1
    ? Nine1()
    : i == 2
    ? Nine2()
    : i == 3
    ? Nine3()
    : i == 4
    ? Nine4()
    : i == 5
    ? Nine5()
    : i == 6
    ? Nine6()
    : i == 7
    ? Nine7()
    : i == 8
    ? Nine8()
    : Nine9();

abstract interface class Node {
  Meta meta();
}

class File implements Node {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

class Entry {
  Entry(this.name, this.node);
  final String name;
  final Node node;
}

class Dir implements Node {
  final Meta _m = Meta();
  final List<Entry> entries = [];
  @override
  Meta meta() => _m;

  void add(String n, Node x) {
    entries.add(Entry(n, x));
  }

  Node? open(String n) {
    for (final e in entries) {
      if (e.name == n) return e.node;
    }
    return null;
  }
}

// Implementations by extends and by a mixin.
abstract class Base {
  Meta meta();
}

class Extended extends Base {
  final Meta _m = Meta();
  @override
  Meta meta() => _m;
}

mixin HasMeta implements Base {
  final Meta _mixed = Meta();
  @override
  Meta meta() => _mixed;
}

class Mixed extends Base with HasMeta {}

Base pickBase(int i) => i == 1 ? Extended() : Mixed();

abstract interface class Got {
  Meta get meta;
}

class Got1 implements Got {
  final Meta _m = Meta();
  @override
  Meta get meta => _m;
}

class Got2 implements Got {
  final Meta _m = Meta();
  @override
  Meta get meta => _m;
}

Got pickGot(int i) => i == 1 ? Got1() : Got2();
