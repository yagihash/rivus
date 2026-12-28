import 'package:wrap/wrap.dart';

String source() => 'x';

void sink(Object? v) {}

// the dependency is used, so that its classes are candidates of the members of a list
Iterable<int> used() => WrappedList<int>([]);
