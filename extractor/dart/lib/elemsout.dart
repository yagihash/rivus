part of 'lower.dart';

// A member of the SDK that hands out an element of a collection (`l.first`) or a new collection of its elements (`l.toList()`,
// `List.of(l)`) is modelled as a move of the whole collection to the result, which mixes the fields of the elements. Where the
// elements are objects, the call says so (`elems`, ir.Instr.Elems): the engine leaves that move out and reads the elements into
// the result, field by field. Which element is read is not told apart. A member whose elements are what a function returns
// (`l.map(f)`) says so as well (_mappingMembers).
//
// A copy of a map (`Map.of(m)`, `o.addAll(m)`) is such a move too: the call says that the entries are put in a map
// (`elems: entries`), and the engine copies each to its own place. A spread of a map (`{...m}`) reads its values with a
// call of `Map.values`, which says `element`: the fields of a value stay apart, and the keys are not told apart.

/// What the result of a member is: one element of the receiver, or a new collection of its elements.
enum _Out { element, copy }

const _elemsOut = {
  'dart:core#Iterable.first': _Out.element,
  'dart:core#Iterable.last': _Out.element,
  'dart:core#Iterable.single': _Out.element,
  'dart:core#Iterable.elementAt': _Out.element,
  'dart:core#Iterable.firstWhere': _Out.element,
  'dart:core#Iterable.lastWhere': _Out.element,
  'dart:core#Iterable.singleWhere': _Out.element,
  'dart:core#List.first': _Out.element,
  'dart:core#List.last': _Out.element,
  'dart:core#List.single': _Out.element,
  'dart:core#List.elementAt': _Out.element,
  'dart:collection#IterableExtensions.firstOrNull': _Out.element,
  'dart:collection#IterableExtensions.lastOrNull': _Out.element,
  'dart:collection#IterableExtensions.singleOrNull': _Out.element,
  'dart:collection#IterableExtensions.elementAtOrNull': _Out.element,
  'dart:collection#Queue.removeFirst': _Out.element,
  'dart:collection#Queue.removeLast': _Out.element,
  'dart:core#Map.putIfAbsent': _Out.element,
  'dart:core#Map.update': _Out.element,
  'dart:core#Iterable.toList': _Out.copy,
  'dart:core#Iterable.toSet': _Out.copy,
  'dart:core#Iterable.where': _Out.copy,
  'dart:core#Iterable.whereType': _Out.copy,
  'dart:core#Iterable.take': _Out.copy,
  'dart:core#Iterable.takeWhile': _Out.copy,
  'dart:core#Iterable.skip': _Out.copy,
  'dart:core#Iterable.skipWhile': _Out.copy,
  'dart:core#List.reversed': _Out.copy,
  'dart:core#List.sublist': _Out.copy,
  'dart:core#List.getRange': _Out.copy,
};

/// The constructors whose one argument's elements are the elements of what they make.
const _copyingConstructors = {
  'dart:core#List.of',
  'dart:core#List.from',
  'dart:core#List.unmodifiable',
  'dart:core#Set.of',
  'dart:core#Set.from',
  'dart:core#Set.unmodifiable',
};

/// The constructors that make a map of the entries of their one argument, each at its own key (`elems: entries`). `addAll`
/// puts the entries of its argument in the receiver the same way.
const _entryConstructors = {
  'dart:core#Map.of',
  'dart:core#Map.from',
  'dart:core#Map.unmodifiable',
};

/// Whether the entries of a value of the static type [t] are copied by the engine: it is a map, no body of the program
/// may run to read them, and its keys and values are of named types all the way down. A read through a value of no class
/// (`Object`, `dynamic`) does not follow what the cells hold, so only the move of the whole map finds what is below one.
bool _copiesEntries(FnLower f, DartType? t) {
  final owner = _iterableClass(t);
  return owner != null && _mapValue(t) != null && !_readsOwnElements(f, owner) && _namedThroughout(f, t, {});
}

/// Whether everything that is read from a value of the static type [t] has a named type: a scalar, a function, a list, set,
/// map, iterable or record of such, or a class of the program that has no subtype and whose getters give such. Anything
/// else is taken to hold a value of no class. [seen] are the classes that are being looked into.
bool _namedThroughout(FnLower f, DartType? t, Set<InterfaceElement> seen) {
  bool all(Iterable<DartType> types) => types.every((x) => _namedThroughout(f, x, seen));
  if (t is FunctionType) return true;
  if (t is RecordType) return all([...t.positionalFields.map((x) => x.type), ...t.namedFields.map((x) => x.type)]);
  if (t is! InterfaceType) return false;
  final cls = t.element;
  final uri = cls.library.uri;
  if (uri.toString() == 'dart:core') {
    return switch (cls.name) {
      'bool' || 'String' || 'int' || 'double' || 'num' || 'Null' => true,
      'List' || 'Set' || 'Map' || 'Iterable' => all(t.typeArguments),
      _ => false,
    };
  }
  if (uri.scheme == 'dart' || cls is! ClassElement || f.prog.hasSubtype(cls) || !all(t.typeArguments)) return false;
  if (!seen.add(cls)) return true;
  return [t, ...t.allSupertypes.where((s) => !s.isDartCoreObject)].every((s) => all(s.getters.where((g) => !g.isStatic).map((g) => g.returnType)));
}

/// The members whose result's elements are what the function given to them returns (`elems: mapped`): what a bundled row of
/// calls returns is written to the elements of the result, so that its fields stay apart where an element is read.
const _mappingMembers = {
  'dart:core#Iterable.map',
  'dart:core#List.map',
  'dart:core#Iterable.generate',
  'dart:core#List.generate',
};

/// Whether what is handed out is an object, whose fields are to be kept apart: the result itself, or the elements of the new
/// collection. A value (a number, a string) has no field, and reading it as an element would only say that the elements are not
/// told apart.
bool _holdsObjects(_Out out, DartType? result) {
  final c = typeClass(out == _Out.element ? result : FnLower._iterableElement(result));
  return c == 'pointer' || c == 'struct';
}

/// The class whose members say how the elements of a value of the static type [t] are read; null when the type names no class
/// (`dynamic`, a type parameter), and then it cannot be told whether a body of the program reads them.
InterfaceElement? _iterableClass(DartType? t) => t is InterfaceType ? t.element : null;

/// The type of the values of a map of the static type [t]; null when [t] names no map.
DartType? _mapValue(DartType? t) {
  final args = t is InterfaceType ? (t.element.name == 'Map' ? t : t.allSupertypes.where((s) => s.element.name == 'Map').firstOrNull)?.typeArguments : null;
  return args != null && args.length == 2 ? args[1] : null;
}
