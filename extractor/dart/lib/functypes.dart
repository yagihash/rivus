// The types of the functions that the program uses as values, and the static types of the called function values: the
// core leaves out of a call of a value the functions whose type is not a subtype of the value's (`final Op f = o; f(1)`
// does not call a `String Function(String)` that flowed to `o`). Dart's types are sound, so a variable of a function type
// holds a value whose type is a subtype of it.
//
// Only the types that say all they mean get a key: no type parameter in them (a method of a generic class, a generic
// function: the value's type is an instantiation that the declaration does not show), no type that did not resolve. A
// function's type is the one it is declared with, so only the functions whose tear-off has that type are given one: the
// functions of the library, the static methods, the constructors and the closures. An instance method is left out (a
// `covariant` parameter makes the type of its tear-off wider than the declaration). Two types are compared only when they
// come from the same analysis (`-C` at the parent of several packages makes one for each). A function or a call without a
// key is never left out by the core.
import 'package:analyzer/dart/analysis/session.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/type.dart';

import 'irjson.dart';

class _Key {
  _Key(this.id, this.type, this.lib);
  final String id;
  final FunctionType type;
  final LibraryElement lib;
  AnalysisSession get session => lib.session;
}

class FuncTypes {
  final _byDisplay = <String, List<_Key>>{};
  final _funcs = <_Key, Set<String>>{}; // a type of functions used as values -> the functions
  final _called = <_Key>{}; // the static types of called values

  /// The key of [t] (seen in [lib]), or null when it has none.
  _Key? _key(DartType? t, LibraryElement? lib) {
    if (t is! FunctionType || lib == null || !_closed(t)) return null;
    final display = t.getDisplayString();
    final same = _byDisplay.putIfAbsent(display, () => []);
    for (final k in same) {
      if (identical(k.session, lib.session) && k.type == t) return k;
    }
    final k = _Key(same.isEmpty ? display : '$display#${same.length + 1}', t, lib);
    same.add(k);
    return k;
  }

  /// The function [id] (declared with the type [t] in [lib]) is used as a value.
  void func(String id, DartType? t, LibraryElement? lib) {
    final k = _key(t, lib);
    if (k != null) _funcs.putIfAbsent(k, () => {}).add(id);
  }

  /// The key of the static type [t] of a value that is called in [lib], for the callee of the call (null for none).
  String? called(DartType? t, LibraryElement? lib) {
    final k = _key(t, lib);
    if (k == null) return null;
    _called.add(k);
    return k.id;
  }

  /// Writes the records: for each type of functions used as values, the types of called values that it is not a subtype of.
  void write(StreamOut out) {
    final keys = _funcs.keys.toList()..sort((a, b) => a.id.compareTo(b.id));
    for (final s in keys) {
      final not = <String>[];
      for (final t in _called) {
        if (!identical(s.session, t.session)) continue;
        if (!s.lib.typeSystem.isSubtypeOf(s.type, t.type)) not.add(t.id);
      }
      if (not.isEmpty) continue;
      out.funcType(s.id, _funcs[s]!.toList()..sort(), not..sort());
    }
  }
}

/// Whether [t] names no type parameter and nothing that did not resolve.
bool _closed(DartType t) {
  if (t is TypeParameterType || t is InvalidType) return false;
  if (t is FunctionType) {
    return t.typeParameters.isEmpty && _closed(t.returnType) && t.formalParameters.every((p) => _closed(p.type));
  }
  if (t is InterfaceType) return t.typeArguments.every(_closed);
  if (t is RecordType) return t.positionalFields.every((f) => _closed(f.type)) && t.namedFields.every((f) => _closed(f.type));
  return true;
}
