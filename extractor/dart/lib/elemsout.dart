part of 'lower.dart';

// A member of the SDK that hands out an element of a collection (`l.first`) or a new collection of its elements (`l.toList()`,
// `List.of(l)`) is modelled as a move of the whole collection to the result, which mixes the fields of the elements. Where the
// elements are objects, the call says so (`elems`, ir.Instr.Elems): the engine leaves that move out and reads the elements into
// the result, field by field. Which element is read is not told apart. A member whose elements are what a function returns
// (`l.map(f)`) says so as well (_mappingMembers).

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
