// Generic classes of a dependency: they know the value they hold only as a type parameter.
class Gc<T> {
  Gc(this.n);
  final T n;
}

Gc<T> wrap<T>(T s) => Gc<T>(s);

abstract class Gb<T> {
  void put(T s) => onC(Gc<T>(s));
  void onC(Gc<T> c) {}
}
