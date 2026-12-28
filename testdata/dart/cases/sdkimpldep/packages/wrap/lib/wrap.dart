// A dependency with a map of its own, as package:collection has.
class WrappedMap implements Map<dynamic, dynamic> {
  Map<RK, RV> cast<RK, RV>() => <RK, RV>{};
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}
