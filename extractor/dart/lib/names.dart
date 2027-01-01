// Names and classes of Dart things, as the rules and the IR write them.
//
// A symbol is "<library uri>#<Type>.<member>", for example
// "package:shelf/src/request.dart#Request.url", and "<library uri>#<name>" for
// a top level function. A constructor is "Type.new" or "Type.name".
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/type.dart';

/// The libraries of the SDK that others export are named by the library
/// people import: HttpRequest is declared in dart:_http and imported from
/// dart:io.
const _publicLibrary = {
  'dart:_http': 'dart:io',
};

String libraryUri(Element e) {
  final lib = e.library;
  if (lib == null) return '';
  final uri = lib.uri.toString();
  return _publicLibrary[uri] ?? uri;
}

String _name(Element e) => e.name ?? '';

/// The symbol of a function, method, constructor, accessor or variable.
String symbolOf(Element e) {
  final base = e.baseElement;
  final enclosing = base.enclosingElement;
  final uri = libraryUri(base);
  var name = _name(base);
  if (base is ConstructorElement) {
    name = name.isEmpty ? 'new' : name;
  }
  // The unary minus has no parameter and the binary one has one, and the
  // analyzer gives both the name "-": they are two methods (Int32 of fixnum
  // declares both), so the identity tells them apart as Dart's own name does.
  if (base is MethodElement && name == '-' && base.formalParameters.isEmpty) {
    name = 'unary-';
  }
  // A class can have a named constructor and a method of the same name
  // (Utf8BytesScanner.createRecoveryOptionScanner; or a getter): the method gets a mark.
  if ((base is MethodElement || base is GetterElement) && enclosing is InterfaceElement && enclosing.constructors.any((c) => (c.name ?? '') == name)) {
    name = '$name()';
  }
  // The setter of a field is named "x=" by the analyzer; the rules speak of
  // the field. (The operator "[]=" is a method and keeps its name.)
  if (base is SetterElement && name.endsWith('=')) name = name.substring(0, name.length - 1);
  if (enclosing is InterfaceElement) {
    return '$uri#${_name(enclosing)}.$name';
  }
  if (enclosing is ExtensionElement) {
    // an extension without a name: several of them can be in one library,
    // each with a member of the same name; the extended type and the place tell them apart
    final ext = _name(enclosing).isNotEmpty ? _name(enclosing) : '(on ${typeId(enclosing.extendedType)}@${enclosing.firstFragment.offset})';
    return '$uri#$ext.$name';
  }
  return '$uri#$name';
}

/// The identity of a function: its symbol, and "=" for a setter, which the
/// getter of the same name would otherwise share.
String funcId(Element e) {
  final base = e.baseElement;
  return base is SetterElement ? '${symbolOf(base)}=' : symbolOf(base);
}

/// The identity of a type for the IR: "<library uri>#<Name>", without the
/// type arguments.
String typeId(DartType? t) {
  if (t is InterfaceType) {
    return '${libraryUri(t.element)}#${_name(t.element)}';
  }
  if (t is FunctionType) return 'Function';
  if (t is TypeParameterType) return typeId(t.bound);
  if (t == null) return '';
  return 'dynamic';
}

/// Whether [t] is a `Future` or a `FutureOr`: what `await` takes, which is the value that is waited for.
bool isFuture(DartType? t) =>
    t is InterfaceType && libraryUri(t.element) == 'dart:async' && (_name(t.element) == 'Future' || _name(t.element) == 'FutureOr');

/// Whether a value of [t] may be an object that [t] names no class of: `dynamic`, `Object`, a `Future` or a `FutureOr`,
/// and a type variable bounded by one of them or not bounded ([typeId] is its bound's). An element that is read into a
/// local has to keep such a type, which is what the engine's `noClass` reads to look for an object behind the slot.
bool mayHideObject(DartType? t) =>
    const {'dynamic', 'dart:core#Object', 'dart:async#Future', 'dart:async#FutureOr'}.contains(typeId(t));

/// How the engine sees a type: a value that stands for itself, or one that
/// refers to storage (an object, a collection).
String typeClass(DartType? t) {
  if (t is InterfaceType) {
    final uri = libraryUri(t.element);
    final name = _name(t.element);
    if (uri == 'dart:core') {
      switch (name) {
        case 'bool':
          return 'bool';
        case 'String':
          return 'string';
        case 'int':
        case 'double':
        case 'num':
          return 'number';
        case 'List':
        case 'Set':
        case 'Map':
        case 'Iterable':
        case 'Iterator':
          return 'container';
        case 'Object':
        case 'Null':
        case 'Type':
        case 'Symbol':
        case 'Enum':
        case 'Record':
          return 'other';
      }
    }
    // await is transparent: a Future is the value that is waited for, so it refers to storage when that value does
    if (isFuture(t)) return typeClass(t.typeArguments.first);
    if (uri == 'dart:async') return 'other'; // a Stream holds the values that `await for` takes out
    if (uri == 'dart:collection') return 'container';
    if (t.element is EnumElement) return 'other';
    return 'pointer';
  }
  if (t is FunctionType) return 'func';
  if (t is RecordType) return 'struct';
  // A type variable is the object that its bound names: the declared one (`T extends Box`), or the one that `is` narrowed
  // it to (`X & Box`, whose bound is Box). A bound that is a value (`T extends String`) stays "other", as a variable
  // without a bound does: the code of a generic function knows a value of it only as what it was given.
  if (t is TypeParameterType) {
    final c = typeClass(t.bound);
    return c == 'pointer' || c == 'container' ? c : 'other';
  }
  return 'other';
}

/// Reports whether a field of the declared type [declared], read as [read],
/// may hold its object in either of the two places the engine has for a field.
/// A reference is stored in one place and a value in the other; the code of a
/// generic class knows a field of a type parameter only as a value, and the code
/// that puts the type argument in knows it as a reference. So a store of one side
/// can be read by the other. A type that holds no object (a String, a number, a
/// bool) is read where it was stored.
bool erasedSlot(DartType declared, DartType? read) =>
    declared is TypeParameterType && const {'pointer', 'container', 'other'}.contains(typeClass(read));

/// The entry that marks a `field_store` into a field declared of a type
/// parameter: the generic class copies the value in as a value, though the code
/// that put the type argument in may have handed it a reference, which a write
/// through the field must reach (see [erasedSlot]).
Map<String, Object> erasedStore(DartType? declared) => declared is TypeParameterType ? const {'operator': 'erased'} : const {};

/// The parameters in the order the IR has them: the positional ones as
/// declared, then the named ones by name. A method and its overrides may
/// declare the named parameters in another order; by name they line up.
List<FormalParameterElement> orderedParams(ExecutableElement el) {
  final all = el.formalParameters.map((p) => p.baseElement).toList();
  final positional = all.where((p) => !p.isNamed).toList();
  final named = all.where((p) => p.isNamed).toList()..sort((a, b) => (a.name ?? '').compareTo(b.name ?? ''));
  return [...positional, ...named];
}

/// The type as a reader writes it.
String displayType(DartType? t) => t?.getDisplayString() ?? '';
