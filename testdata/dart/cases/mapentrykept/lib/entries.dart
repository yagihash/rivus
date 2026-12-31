// Flows through the entries of a map that do not read the key and the value by name. Each function that ends in F has a finding. They are apart
// from mapentry because a class of the program that is an Iterable is a candidate of every for-in over an Iterable there.
import 'dart:collection';

import 'lib.dart';

List<MapEntry<String, String>> _list(Map<String, String> m) => [...m.entries];

// an entry that was kept in a list and that a callback of Map.map hands back, whatever its arguments are
void storedEntryKeyF() {
  final l = [...{source(): 'a'}.entries];
  for (final k in {'x': 1}.map((a, b) => l[0]).keys) {
    sink(k);
  }
}

void storedEntryValueF() {
  final l = [...{'a': source()}.entries];
  for (final x in {'x': 1}.map((a, b) => l[0]).values) {
    sink(x);
  }
}

// entries that an Iterable of the program holds in a field
class _Held extends IterableBase<MapEntry<String, String>> {
  final List<MapEntry<String, String>> held;
  _Held(this.held);
  @override
  Iterator<MapEntry<String, String>> get iterator => held.iterator;
}

void ownIterableF() {
  for (final k in Map.fromEntries(_Held([MapEntry(source(), 'a')])).keys) {
    sink(k);
  }
}

void ownIterableOfEntriesF() {
  for (final k in Map.fromEntries(_Held(_list({source(): 'a'}))).keys) {
    sink(k);
  }
}
