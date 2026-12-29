// Holds the function type that a model row writes against the function of the
// same name in the program: a row was checked against one version of a package,
// and the program may use another.
//
// A signature is a Dart function type, such as
// "Future<Response> Function(Uri, {Map<String, String>? headers})". It is
// matched against the element's type, so the names of positional parameters and
// of the function's own type parameters do not count, the order of the named
// parameters does not count, and a typedef and the type it stands for are the
// same. A type is written by its name alone, without the library that declares
// it: a package moves a class between its src/ libraries without changing what
// its users see. A generic type or typedef written without type arguments is the
// one filled with its bounds, as Dart reads it: "Box" is "Box<num>" for a
// "Box<T extends num>", and "List" is "List<dynamic>". A getter is "T Function()", a setter "void Function(T)" and a
// constructor "Type Function(...)". internal/sigcheck does the same for Go.
import 'package:analyzer/dart/analysis/utilities.dart';
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/nullability_suffix.dart';
import 'package:analyzer/dart/element/type.dart';

import 'exports.dart';
import 'names.dart';

/// What a program says of a row that names a function.
enum SignatureCheck {
  /// The function is there, and its type is the one the row writes (a row that
  /// writes none matches by name).
  match,

  /// The function is there with another type.
  mismatch,

  /// The program has no function of that name.
  notFound,

  /// No function fits, and a type of one does not resolve: it cannot be told.
  typeErrors,

  /// What the row writes does not read as a function type.
  unreadable,
}

/// Finds the functions of a program by their symbols.
class SignatureIndex {
  // A getter and a setter share a symbol.
  final _functions = <String, List<ExecutableElement>>{};

  /// Indexes the libraries and all that they import or export. A function is found by where it is declared and by the
  /// names that the libraries export it under ([exportedNames]), which a row may write.
  SignatureIndex(Iterable<LibraryElement> roots) {
    final seen = <LibraryElement>{};
    final queue = [...roots];
    while (queue.isNotEmpty) {
      final lib = queue.removeLast();
      if (!seen.add(lib)) continue;
      _add(lib);
      _addExported(lib);
      queue.addAll(lib.exportedLibraries);
      for (final f in lib.fragments) {
        queue.addAll(f.importedLibraries);
      }
    }
  }

  void _add(LibraryElement lib) {
    final found = <ExecutableElement>[...lib.topLevelFunctions, ...lib.getters, ...lib.setters];
    final types = <InstanceElement>[...lib.classes, ...lib.mixins, ...lib.enums, ...lib.extensions, ...lib.extensionTypes];
    for (final t in types) {
      found.addAll(_members(t));
    }
    for (final e in found) {
      (_functions[symbolOf(e)] ??= []).add(e);
    }
  }

  void _addExported(LibraryElement lib) {
    for (final x in exportedNames([lib])) {
      final el = x.element;
      for (final f in [
        // the namespace has the getter and the setter under two names, and exportedNames gives the first: take both
        if (el is PropertyAccessorElement) ...[?el.variable.getter, ?el.variable.setter] else if (el is ExecutableElement) el,
        if (el is InstanceElement) ..._members(el),
      ]) {
        final symbol = symbolOf(f);
        (_functions['${x.from}${symbol.substring(symbol.indexOf('#'))}'] ??= []).add(f);
      }
    }
  }

  List<ExecutableElement> _members(InstanceElement t) => [...t.methods, ...t.getters, ...t.setters, if (t is InterfaceElement) ...t.constructors];

  /// The types of the functions of that name, once each and in order.
  List<String> types(String symbol) => {for (final e in _functions[symbol] ?? const <ExecutableElement>[]) e.type.getDisplayString()}.toList()..sort();

  /// Holds the signature that a row writes for [symbol] against the program. A
  /// null or empty signature asks only for the name. One that does not read as
  /// a function type is said so, whether the program has the function or not.
  SignatureCheck check(String symbol, [String? signature]) {
    GenericFunctionType? written;
    if (signature != null && signature.isNotEmpty) {
      written = _parse(signature);
      if (written == null) return SignatureCheck.unreadable;
    }
    final found = _functions[symbol];
    if (found == null) return SignatureCheck.notFound;
    if (written == null) return SignatureCheck.match;
    for (final e in found) {
      // the type parameters of the enclosing class are named by the program
      final enclosing = e.enclosingElement;
      final names = <String, TypeParameterElement>{
        if (enclosing is InstanceElement)
          for (final p in enclosing.typeParameters) p.name ?? '': p,
      };
      if (_matches(written, e.type, names)) return SignatureCheck.match;
    }
    return found.any((e) => _unresolved(e.type)) ? SignatureCheck.typeErrors : SignatureCheck.mismatch;
  }
}

/// Whether a part of the type did not resolve.
bool _unresolved(DartType t) {
  if (t is InvalidType) return true;
  if (t.alias?.typeArguments.any(_unresolved) ?? false) return true;
  if (t is InterfaceType) return t.typeArguments.any(_unresolved);
  if (t is RecordType) return t.positionalFields.any((f) => _unresolved(f.type)) || t.namedFields.any((f) => _unresolved(f.type));
  if (t is FunctionType) {
    return _unresolved(t.returnType) || t.formalParameters.any((p) => _unresolved(p.type)) || t.typeParameters.any((p) => p.bound != null && _unresolved(p.bound!));
  }
  return false;
}

GenericFunctionType? _parse(String signature) {
  final r = parseString(content: 'typedef _S = $signature;', throwIfDiagnostics: false);
  if (r.errors.isNotEmpty || r.unit.declarations.length != 1) return null;
  final d = r.unit.declarations.single;
  if (d is! GenericTypeAlias) return null;
  final t = d.type;
  return t is GenericFunctionType ? t : null;
}

bool _matches(TypeAnnotation written, DartType t, Map<String, TypeParameterElement> names) {
  final nullable = written.question != null;
  final isNullable = t.nullabilitySuffix == NullabilitySuffix.question;
  if (written is NamedType) {
    final name = written.name.lexeme;
    final args = written.typeArguments?.arguments ?? const <TypeAnnotation>[];
    final alias = t.alias;
    // a typedef of a nullable type has its "?" without one being written
    final ofNullable = alias != null && alias.element.aliasedType.nullabilitySuffix == NullabilitySuffix.question;
    if (alias != null && alias.element.name == name && (nullable == isNullable || ofNullable && isNullable)) {
      final element = alias.element;
      // no alias comes back for a typedef of its own parameter whose bound does
      // not resolve
      List<DartType>? filled() => element.library.typeSystem.instantiateTypeAliasToBounds(element: element, nullabilitySuffix: NullabilitySuffix.none).alias?.typeArguments;
      if (_argumentsMatch(args, alias.typeArguments, filled, names)) return true;
    }
    if (t is DynamicType) return name == 'dynamic';
    if (t is VoidType) return name == 'void';
    if (nullable != isNullable) return false;
    if (t is TypeParameterType) return args.isEmpty && names[name] == t.element;
    if (names.containsKey(name)) return false;
    if (t is NeverType) return name == 'Never';
    if (t is! InterfaceType || t.element.name != name) return false;
    final element = t.element;
    List<DartType> filled() => element.library.typeSystem.instantiateInterfaceToBounds(element: element, nullabilitySuffix: NullabilitySuffix.none).typeArguments;
    return _argumentsMatch(args, t.typeArguments, filled, names);
  }
  if (nullable != isNullable) return false;
  if (written is GenericFunctionType) return t is FunctionType && _functionMatches(written, t, names);
  if (written is RecordTypeAnnotation) {
    if (t is! RecordType) return false;
    final positional = written.positionalFields.map((f) => f.type).toList();
    if (!_allMatch(positional, [for (final f in t.positionalFields) f.type], names)) return false;
    final named = written.namedFields?.fields ?? const <RecordTypeAnnotationNamedField>[];
    if (named.length != t.namedFields.length) return false;
    final byName = {for (final f in t.namedFields) f.name: f.type};
    return named.every((f) {
      final ft = byName[f.name.lexeme];
      return ft != null && _matches(f.type, ft, names);
    });
  }
  return false;
}

/// Holds the type arguments that a row writes against those of a type. [filled]
/// gives the arguments that Dart puts where none are written, or null when they
/// cannot be told.
bool _argumentsMatch(List<TypeAnnotation> written, List<DartType> types, List<DartType>? Function() filled, Map<String, TypeParameterElement> names) {
  if (written.isNotEmpty) return _allMatch(written, types, names);
  final bounds = filled();
  if (bounds == null) return false;
  for (var i = 0; i < types.length; i++) {
    if (types[i] != bounds[i]) return false;
  }
  return true;
}

bool _allMatch(List<TypeAnnotation> written, List<DartType> types, Map<String, TypeParameterElement> names) {
  if (written.length != types.length) return false;
  for (var i = 0; i < written.length; i++) {
    if (!_matches(written[i], types[i], names)) return false;
  }
  return true;
}

bool _functionMatches(GenericFunctionType written, FunctionType t, Map<String, TypeParameterElement> outer) {
  // the function's own type parameters are matched by their position
  final own = written.typeParameters?.typeParameters ?? const <TypeParameter>[];
  if (own.length != t.typeParameters.length) return false;
  final names = {...outer};
  for (var i = 0; i < own.length; i++) {
    names[own[i].name.lexeme] = t.typeParameters[i];
  }
  for (var i = 0; i < own.length; i++) {
    final bound = own[i].bound;
    final of = t.typeParameters[i].bound;
    if (bound == null ? of != null : of == null || !_matches(bound, of, names)) return false;
  }
  final result = written.returnType;
  if (result == null ? t.returnType is! DynamicType : !_matches(result, t.returnType, names)) return false;

  final params = written.parameters.parameters;
  if (params.length != t.formalParameters.length) return false;
  bool same(FormalParameter w, FormalParameterElement p) {
    final type = w.type;
    return type != null &&
        w.functionTypedSuffix == null &&
        w.isRequiredPositional == p.isRequiredPositional &&
        w.isOptionalPositional == p.isOptionalPositional &&
        w.isRequiredNamed == p.isRequiredNamed &&
        w.isOptionalNamed == p.isOptionalNamed &&
        _matches(type, p.type, names);
  }

  final positional = params.where((p) => !p.isNamed).toList();
  final of = t.formalParameters.where((p) => !p.isNamed).toList();
  if (positional.length != of.length) return false;
  for (var i = 0; i < of.length; i++) {
    if (!same(positional[i], of[i])) return false;
  }
  final byName = {
    for (final p in t.formalParameters)
      if (p.isNamed) p.name: p,
  };
  return params.where((p) => p.isNamed).every((w) {
    final p = byName[w.name?.lexeme];
    return p != null && same(w, p);
  });
}
