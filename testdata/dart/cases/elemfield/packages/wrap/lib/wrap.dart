import 'dart:collection';

// A list of a dependency with an iterator of its own, as package:collection has.
class WrappedList<E> extends ListBase<E> {
  WrappedList(this._base);
  final List<E> _base;
  int get length => _base.length;
  set length(int n) => _base.length = n;
  E operator [](int i) => _base[i];
  void operator []=(int i, E v) => _base[i] = v;
  Iterator<E> get iterator => WrappedIterator<E>(_base.iterator);
}

class WrappedIterator<E> implements Iterator<E> {
  WrappedIterator(this._it);
  final Iterator<E> _it;
  E get current => _it.current;
  bool moveNext() => _it.moveNext();
}
