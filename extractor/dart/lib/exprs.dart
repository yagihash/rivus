part of 'lower.dart';

// Expressions. Each returns the local that holds the value.

int lowerExpr(FnLower f, Expression e) {
  if (f.cur == null) return f.nilConst(Pos.none);
  switch (e) {
    case ParenthesizedExpression():
      return lowerExpr(f, e.expression);
    case IntegerLiteral():
      return f.constant('int', '${e.value}', e.staticType, f.pos(e));
    case DoubleLiteral():
      return f.constant('float', '${e.value}', e.staticType, f.pos(e));
    case BooleanLiteral():
      return f.constant('bool', '${e.value}', e.staticType, f.pos(e));
    case NullLiteral():
      return f.nilConst(f.pos(e));
    case SimpleStringLiteral():
      return f.constant('string', e.value, e.staticType, f.pos(e));
    case AdjacentStrings():
      return _concat(f, [for (final s in e.strings) lowerExpr(f, s)], e);
    case StringInterpolation():
      return _interpolation(f, e);
    case SymbolLiteral():
      return f.constant('string', e.toSource(), e.staticType, f.pos(e));
    case ThisExpression():
      return f.readVar(thisKey, e.staticType, f.pos(e));
    case SuperExpression():
      return f.readVar(thisKey, e.staticType, f.pos(e));
    case SimpleIdentifier():
      return _identifier(f, e);
    case PrefixedIdentifier():
      return _prefixed(f, e);
    case PropertyAccess():
      return _propertyAccess(f, e);
    case MethodInvocation():
      return _methodInvocation(f, e);
    case FunctionExpressionInvocation():
      return _functionInvocation(f, e);
    case InstanceCreationExpression():
      return _creation(f, e);
    case AssignmentExpression():
      return _assignment(f, e);
    case BinaryExpression():
      return _binary(f, e);
    case PrefixExpression():
      return _prefix(f, e);
    case PostfixExpression():
      return _postfix(f, e);
    case IndexExpression():
      return _index(f, e);
    case ConditionalExpression():
      return _conditional(f, e);
    case AwaitExpression():
      return _await(f, e);
    case ThrowExpression():
      final v = lowerExpr(f, e.expression);
      f.thr(v, f.pos(e));
      return f.nilConst(Pos.none);
    case RethrowExpression():
      if (f.caught.isNotEmpty) f.thr(f.caught.last, f.pos(e));
      return f.nilConst(Pos.none);
    case AsExpression():
      final v = lowerExpr(f, e.expression);
      final d = f.tmp(e.staticType);
      // a cast is not a conversion: the value is the same one, seen as another type (the
      // engine's type_assert reads the value out of an interface box, which Dart has not)
      f.emit('copy', dsts: [d], args: [v], at: f.pos(e));
      return d;
    case IsExpression():
      final v = lowerExpr(f, e.expression);
      final tn = f.constant('string', e.type.toSource(), null, f.pos(e));
      final d = f.local('', null);
      f.out.locals[d] = Local('', 'dart:core#bool', 'bool');
      f.emit('binop', dsts: [d], args: [v, tn], at: f.pos(e), more: {'operator': e.notOperator == null ? 'is' : 'is!'});
      return d;
    case ListLiteral():
      return _collection(f, e, e.elements, isMap: false);
    case SetOrMapLiteral():
      return _collection(f, e, e.elements, isMap: e.isMap);
    case CascadeExpression():
      return _cascade(f, e);
    case FunctionExpression():
      return lowerClosure(f, e);
    case SwitchExpression():
      return _switchExpression(f, e);
    case RecordLiteral():
      return _record(f, e);
    case PatternAssignment():
      final v = lowerExpr(f, e.expression);
      final miss = f.newBlock();
      f.bindPattern(e.pattern, v, miss);
      final matched = f.newBlock();
      f.jump(matched);
      f.cur = miss;
      f.thr(f.constant('string', 'pattern did not match', null, f.pos(e)), f.pos(e));
      f.cur = matched;
      return v;
    case ExtensionOverride():
      // `Ext(x).m()`: the receiver is the one argument
      final args = e.argumentList.arguments;
      return args.isEmpty ? f.nilConst(f.pos(e)) : lowerExpr(f, args.first.argumentExpression);
    case FunctionReference():
      // `f<T>`: a tear-off with its type arguments, the same function
      return lowerExpr(f, e.function);
    case ImplicitCallReference():
      // `String Function(String) f = o;` with an `o` that has `call`: the tear-off `o.call`, the same as when it is written
      final recv = lowerExpr(f, e.expression);
      return _readMember(f, e.element, recv, e, e.staticType, f.pos(e), dynamicName: 'call');
    case ConstructorReference():
      // `C.new`, `C<T>.named`: a tear-off of the constructor
      final ctor = e.constructorName.element;
      if (ctor == null) {
        f.emit('unsupported', at: f.pos(e), more: {'reason': 'a constructor tear-off that does not resolve: ${e.constructorName.toSource()}'});
        return f.nilConst(f.pos(e));
      }
      final d = f.tmp(e.staticType);
      f.emit('make_closure', dsts: [d], args: const [], at: f.pos(e), more: {'func': funcId(ctor)});
      // the declared type (`Foo<T> Function()`, left without a key), not the one of `Foo<int>.new`: the function is the same for
      // every type argument
      f.prog.funcTypes.func(funcId(ctor), ctor.baseElement.type, ctor.library);
      return d;
    case TypeLiteral():
      return f.constant('string', e.toSource(), e.staticType, f.pos(e));
    case DotShorthandPropertyAccess():
      // `.red`: a static member of the type the context asks for
      return _readMember(f, e.propertyName.element, null, e, e.staticType, f.pos(e, e.propertyName.offset));
    case DotShorthandInvocation():
      return _dotShorthandInvocation(f, e);
    case DotShorthandConstructorInvocation():
      return _dotShorthandConstructor(f, e);
    default:
      f.emit('unsupported', at: f.pos(e), more: {'reason': 'expression ${e.runtimeType}'});
      return f.nilConst(f.pos(e));
  }
}

int _concat(FnLower f, List<int> parts, AstNode at) {
  if (parts.isEmpty) return f.constant('string', '', null, f.pos(at));
  var acc = parts.first;
  for (final p in parts.skip(1)) {
    final d = f.local('', null);
    f.out.locals[d] = Local('', 'dart:core#String', 'string');
    f.emit('binop', dsts: [d], args: [acc, p], at: f.pos(at), more: {'operator': '+'});
    acc = d;
  }
  return acc;
}

int _interpolation(FnLower f, StringInterpolation e) {
  final parts = <int>[];
  for (final el in e.elements) {
    switch (el) {
      case InterpolationString():
        if (el.value.isNotEmpty) parts.add(f.constant('string', el.value, null, f.pos(el)));
      case InterpolationExpression():
        final v = lowerExpr(f, el.expression);
        // what `toString` returns is part of the string. The value is in it beside that (a value that holds a source makes
        // the string tainted whatever the method does) unless the method's result is surely all that is printed
        final t = el.expression.staticType;
        if (t is! InterfaceType || !f.prog.printsOnlyToString(t.element)) parts.add(v);
        final printed = _implicitToString(f, v, t, e);
        if (printed != null) parts.add(printed);
    }
  }
  // An interpolation makes a string even when the value is all there is in it ('$x'): joined to the empty text, what
  // the value holds in its elements, entries and fields is in the string as a whole, and goes where the string goes (a
  // function that takes the string apart sees nothing of the parts of the value). A value typed String is a string already.
  if (parts.length == 1 && e.elements.any((el) => el is InterpolationExpression && !(el.expression.staticType?.isDartCoreString ?? false))) {
    parts.add(f.constant('string', '', null, f.pos(e)));
  }
  return _concat(f, parts, e);
}

/// The method [name] that a value of the type [t] has: the one of its class, or the one it inherits (a mixin's, a superclass's, `Object`'s).
MethodElement? lookUpMethod(DartType? t, String name) {
  if (t is! InterfaceType) return null;
  final cls = t.element;
  for (final c in <InterfaceElement>[cls, for (final s in cls.allSupertypes) s.element]) {
    final m = c.getMethod(name);
    if (m != null && !m.isStatic) return m;
  }
  return null;
}

/// The getter [name] (`keys`, `values`) that a map of the static type [t] has, with the class of the type, when the code reads a body that
/// a call of it may reach (the getter's own, or an override of a subclass): the callee of the spread's call is then that getter, as for `o.keys`.
(PropertyAccessorElement, InterfaceElement)? _spreadGetter(FnLower f, DartType? t, String name) {
  if (t is! InterfaceType) return null;
  final cls = t.element;
  if (cls is ExtensionTypeElement) return null;
  for (final c in <InterfaceElement>[cls, for (final s in cls.allSupertypes) s.element]) {
    final g = c.getGetter(name);
    if (g == null || g.isStatic) continue;
    if (!_hasBodyHere(f, g) && f.prog.candidates(g, cls).isEmpty) return null;
    return (g, cls);
  }
  return null;
}

/// A for-in over a value whose static type has an `iterator` getter that code of the project may run (a class of the project, or a
/// type that one of them is a subclass of) asks that getter for the iterator, as `xs.iterator` does. Returns the iterator, and the
/// type of it, after emitting that call; null for a loop that no such code is behind (a list, a map's keys: `iter.start` is the model).
(int, DartType)? _customIterator(FnLower f, Expression over, int iterable, Pos at) {
  final t = over.staticType;
  final found = _spreadGetter(f, t, 'iterator');
  if (found == null) return null;
  final (g, cls) = found;
  final it = _call(f, g, iterable, const [], g.returnType, over, at, isGetter: true, recvClass: cls);
  return (it, g.returnType);
}

/// The step of a loop that [_customIterator] asked: `moveNext` of the iterator is called, and `current` is read; returns what it gives.
int? _customStep(FnLower f, (int, DartType) iterator, Expression over, Pos at, DartType? element) {
  final (it, t) = iterator;
  if (t is! InterfaceType) return null;
  final m = lookUpMethod(t, 'moveNext');
  if (m != null) _call(f, m, it, const [], m.returnType, over, at, recvClass: t.element);
  for (final c in <InterfaceElement>[t.element, for (final s in t.element.allSupertypes) s.element]) {
    final g = c.getGetter('current');
    // [element] is the type of what the loop takes: the getter that is declared with a type parameter would say nothing of it
    if (g != null && !g.isStatic) return _call(f, g, it, const [], element ?? g.returnType, over, at, isGetter: true, recvClass: t.element);
  }
  return null;
}

/// `'$x'` calls `x.toString()` when the string is built: a call at the string, made on what the type of `x` says (the
/// `toString` it declares or inherits, and the ones that a subclass overrides it with). Said only for a class of the code, and when some code of the
/// program is behind it: `'$n'` of an `int` is no call that anything follows. The call gives back its result (the caller
/// puts it into the string, beside the value itself), or null when there is no call.
int? _implicitToString(FnLower f, int value, DartType? t, StringInterpolation e) {
  final m = lookUpMethod(t, 'toString');
  if (m == null) return null;
  final cls = (t as InterfaceType).element;
  // a value that the SDK types (`Object`, a collection) may be any class: what it prints is not said here (that is every `toString` of the program)
  if (cls.library.uri.scheme == 'dart') return null;
  if (!_hasBodyHere(f, m) && f.prog.candidates(m, cls).isEmpty) return null;
  return _call(f, m, value, const [], m.returnType, e, f.pos(e), recvClass: cls);
}

/// Reads the field [name] of [base], which [field] declares. A `late` field with an initializer runs it at the first read, with
/// what the program holds then: its function (`x$init`, [_lateInitLower]) is called at every read, and the value is what the field
/// holds or what the call gives (which read is the first one is not known).
int fieldRead(FnLower f, FieldElement? field, int base, String name, DartType? t, Pos at, Pos loadAt, [Map<String, Object?> more = const {}]) {
  final init = field == null ? null : f.prog.lateInit(field);
  int? made;
  if (init != null) {
    made = f.tmp(t);
    f.emit('call', dsts: [made], args: [base], at: at, more: {
      'callee': {'kind': 'static', 'func': init}
    });
    f.mayThrow();
  }
  final d = f.tmp(t);
  f.emit('field_load', dsts: [d], args: [base], at: loadAt, more: {'field': name, ...more});
  return made == null ? d : _either(f, name, t, at, [() => made!, () => d]);
}

/// Reading a variable of the library or a static field whose initializer calls something runs the initializer, at the first read:
/// what it runs is the function of the initializer (`x$init`), which the code of the reader does not name. A call at the read that
/// no code is chosen for says so (the graph counts it as unresolved), as the reader would not know.
void _lazyInitCall(FnLower f, Element variable, Pos at) {
  final name = symbolOf(variable);
  if (!f.prog.lazyInits.contains(name)) return;
  f.emit('call', args: [f.nilConst(at)], at: at, more: {
    'callee': {'kind': 'dynamic', 'symbol': '$name\$init', 'candidates': <String>[]}
  });
}

// --- names ----------------------------------------------------------------

/// Whether the element is a variable of a function: a local or a parameter.
// a `this.x` parameter is a parameter too: the initializer list and the body read it as one
bool _isLocal(Element? el) => el is LocalVariableElement || el is FormalParameterElement;

int _identifier(FnLower f, SimpleIdentifier e) {
  final el = e.element ?? _readElementOf(e);
  final at = f.pos(e);
  if (el == null) {
    // `$1`, `$2` in an extension of a record type: the field of this
    if (RegExp(r'^\$\d+$').hasMatch(e.name)) return _recordField(f, f.readVar(thisKey, null, at), e.name, e.staticType, at);
    f.emit('unsupported', at: at, more: {'reason': 'a name that does not resolve: ${e.name}'});
    return f.nilConst(at);
  }
  if (_isLocal(el)) return f.readVar(el.baseElement, e.staticType, at);
  if (el is LocalFunctionElement) return f.readVar(el.baseElement, e.staticType, at);
  return _readMember(f, el, null, e, e.staticType, at);
}

int _prefixed(FnLower f, PrefixedIdentifier e) {
  final pre = e.prefix.element;
  final id = e.identifier.element ?? _readElementOf(e);
  // library prefix or class name: a static member
  if (pre is PrefixElement || pre is InterfaceElement || pre is ExtensionElement) {
    return _readMember(f, id, null, e, e.staticType, f.pos(e, e.identifier.offset));
  }
  final base = lowerExpr(f, e.prefix);
  if (id == null && e.prefix.staticType is RecordType) {
    return _recordField(f, base, e.identifier.name, e.staticType, f.pos(e, e.identifier.offset));
  }
  return _readMember(f, id, base, e, e.staticType, f.pos(e, e.identifier.offset), dynamicName: e.identifier.name);
}

int _propertyAccess(FnLower f, PropertyAccess e) {
  final t = e.target;
  final id = e.propertyName.element ?? _readElementOf(e);
  int? base;
  if (t == null) {
    base = f.cascade;
  } else if (t is SimpleIdentifier && (t.element is PrefixElement || t.element is InterfaceElement)) {
    base = null;
  } else {
    base = lowerExpr(f, t);
  }
  if (id == null && base != null && t?.staticType is RecordType) {
    return _recordField(f, base, e.propertyName.name, e.staticType, f.pos(e, e.propertyName.offset));
  }
  return _readMember(f, id, base, e, e.staticType, f.pos(e, e.propertyName.offset), dynamicName: e.propertyName.name);
}

int _recordField(FnLower f, int base, String name, DartType? t, Pos at) {
  final d = f.tmp(t);
  f.emit('field_load', dsts: [d], args: [base], at: at, more: {'field': name});
  return d;
}

/// The getters or setters that `d.x` (or `d.x = v`) of a value whose type says nothing of it may run: what a call of a method
/// would reach (Program.dynamicCandidates), of the accessors of the name.
List<MethodImpl> _dynamicAccessors(FnLower f, String name, AstNode n, {required bool write}) {
  final target = _receiverOf(n);
  final from = f.unit.unit.declaredFragment?.element;
  final receivers = target == null ? null : dynamicReceiverClasses(target);
  return [
    ...f.prog.dynamicCandidates(write ? '$name=' : name, write ? 1 : 0, const [], from, receivers, accessor),
    // a read of a `late` field runs its initializer, as a getter would be run
    if (!write) ...f.prog.lateInitCandidates(name, from, receivers),
  ];
}

Instr _callAccessors(FnLower f, String name, List<MethodImpl> cands, List<int> dsts, List<int> args, Pos at) {
  final instr = f.emit('call', dsts: dsts, args: args, at: at, more: {
    'callee': {'kind': 'dynamic', 'symbol': 'dart:core#dynamic.$name', 'candidates': [for (final c in cands) c.id]}
  });
  f.mayThrow();
  return instr;
}

/// A read of a member of a `dynamic` value: the field of the name, or what a getter of the name returns. More getters than
/// [maxDynamicAccessors] are not called, and the read of the field says how many there are.
int _dynamicRead(FnLower f, int base, String name, AstNode n, DartType? t, Pos at) {
  final d = f.tmp(t);
  final getters = _dynamicAccessors(f, name, n, write: false);
  final over = getters.length > maxDynamicAccessors;
  f.emit('field_load', dsts: [d], args: [base], at: at, more: {'field': name, if (over) 'uncalled': getters.length});
  if (getters.isEmpty || over) return d;
  Instr? instr;
  final out = _either(f, name, t, at, [
    () {
      final r = f.tmp(t);
      instr = _callAccessors(f, name, getters, [r], [base], at);
      return r;
    },
    () => d,
  ]);
  // `await d.x`: the call is the getter's
  f._lastDynCalls = (result: out, calls: [instr!]);
  return out;
}

/// The value of whichever of [ways] runs, for what may be any of several things. Each is lowered on a way of its own and the
/// ways meet, so that the value is any one of them: copies to one local one after the other would keep only the last. The
/// condition is of no value of the code (no guard of a summary comes from it) and has no place (it is no check); [name] only
/// gives it something to compare.
int _either(FnLower f, String name, DartType? t, Pos at, List<int Function()> ways) {
  final out = f.tmp(t);
  final join = f.newBlock();
  for (var i = 0; i < ways.length; i++) {
    Blk? rest;
    if (i < ways.length - 1) {
      final either = f.unknown(name);
      final way = f.newBlock();
      rest = f.newBlock();
      f.branch(either, way, rest, Pos.none);
      f.cur = way;
    }
    final v = ways[i]();
    f.emit('copy', dsts: [out], args: [v], at: at);
    f.jump(join);
    f.cur = rest;
  }
  f.cur = join;
  return out;
}

/// A write of a member of a `dynamic` value: the field of the name, and the setters of the name ([maxDynamicAccessors] as for a read).
void _dynamicWrite(FnLower f, int base, String name, AstNode n, int value, Pos at) {
  final setters = _dynamicAccessors(f, name, n, write: true);
  final over = setters.length > maxDynamicAccessors;
  f.emit('field_store', args: [base, value], at: at, more: {'field': name, if (over) 'uncalled': setters.length});
  if (setters.isNotEmpty && !over) _callAccessors(f, name, setters, const [], [base, value], at);
}

/// Reads a member (a field, a getter, a tear-off) of [base], or of `this`
/// when there is none and the member is not static.
int _readMember(FnLower f, Element? el, int? base, AstNode n, DartType? t, Pos at, {String? dynamicName}) {
  if (el == null) {
    // a member of a dynamic value: a field of it by name (what it holds is what the
    // member is, more than the truth and never less), or a getter of the name
    if (base != null && dynamicName != null) return _dynamicRead(f, base, dynamicName, n, t, at);
    f.emit('unsupported', at: at, more: {'reason': 'a name that does not resolve: ${dynamicName ?? n.toSource()}'});
    return f.nilConst(at);
  }
  var target = el.baseElement;
  if (target is PropertyAccessorElement && target.isOriginVariable) {
    target = target.variable.baseElement;
  }
  switch (target) {
    case FieldElement():
      if (target.isStatic) {
        return _globalLoad(f, target, t, at);
      }
      final g = target.getter;
      if (g != null && f.prog.overriddenAccessors.contains(funcId(g))) {
        // overridden by a subclass, or without storage of its own: a call (Program.resolveOverriddenFields)
        return _call(f, g, base, const [], t, n, at, isGetter: true);
      }
      final b = base ?? f.readVar(thisKey, null, at);
      final p = f.unit.fieldPos(n, at.offset);
      final operator = erasedSlot(target.type, t)
          ? 'erased'
          : (g == null || !f.prog.storedGetters.contains(funcId(g)) ? 'open' : null);
      return fieldRead(f, target, b, target.name ?? '', t, at, p, {if (operator != null) 'operator': operator});
    case TopLevelVariableElement():
      return _globalLoad(f, target, t, at);
    case PropertyAccessorElement():
      // an explicit getter: a call
      return _call(f, target, base, const [], t, n, at, isGetter: true);
    case ExecutableElement():
      // a method or a function used as a value
      final d = f.tmp(t);
      if (!target.isStatic && target is! ConstructorElement && (target.enclosingElement is InterfaceElement || target.enclosingElement is ExtensionElement)) {
        // an instance method as a value: a bound method, a closure that captures the receiver and
        // calls the method on it (through the receiver's type, as a call does)
        final recv = base ?? f.readVar(thisKey, null, at);
        final id = _boundMethod(f, target, n);
        f.emit('make_closure', dsts: [d], args: [recv], at: at, more: {'func': id});
        return d;
      }
      f.emit('make_closure', dsts: [d], args: const [], at: at, more: {'func': funcId(target)});
      f.prog.funcTypes.func(funcId(target), target.type, target.library);
      return d;
    case ClassElement() || MixinElement() || EnumElement() || ExtensionTypeElement() || TypeAliasElement() || TypeParameterElement() || Element(kind: ElementKind.DYNAMIC || ElementKind.NEVER):
    case PrefixElement() || LibraryElement() || LabelElement() || MultiplyDefinedElement():
      // a type, a namespace or a name that clashes: it carries no value (a local and a parameter are
      // handled by `_identifier` first)
      return f.nilConst(at);
    default:
      f.emit('unsupported', at: at, more: {'reason': 'a member read of an element that is not known: ${target.runtimeType}'});
      return f.nilConst(at);
  }
}

/// The function that stands for `recv.method` used as a value: it takes the arguments of the method, holds
/// the receiver as what it captured, and calls the method on it. One for each method (the receiver is
/// what a closure made of it captures), and one more for each class of receiver that fewer candidates run for.
/// Returns its id.
String _boundMethod(FnLower f, ExecutableElement method, AstNode n) {
  final m = method.baseElement;
  final decl = m.enclosingElement;
  // the class whose candidates the function calls: the declaring one, or the receiver's where fewer of them run for it
  // (a class that inherits the method runs no override of another), as for a direct call
  var cls = decl is InterfaceElement ? decl : null;
  var of = '';
  final narrow = _staticReceiverClass(method, _receiverTypeOf(n));
  if (narrow != null && cls != null && f.prog.candidates(method, narrow).length < f.prog.candidates(method, cls).length) {
    cls = narrow;
    of = '\$${classKey(narrow).replaceAll('#', '.')}';
  }
  // (the id ends in `$bound`, which the core reads)
  final id = '${funcId(m)}$of\$bound${f.out.dep ? '\$dep' : ''}';
  if (!f.prog.boundDone.add(id)) return id;
  final out = FuncOut(id)
    ..symbol = ''
    ..dep = f.out.dep;
  final at = f.pos(n);
  // the place of the method it binds, as a method value of Go (`F$bound`) has: the function stands for the method, and a call of the
  // value is a call of the method there. The tear-off's own place when the file of the method was not read (the SDK's)
  final frag = m.firstFragment;
  final declUnit = f.prog.unitsByPath[frag.libraryFragment.source.fullName];
  out.pos = declUnit == null ? at : declUnit.at(frag.nameOffset ?? frag.offset);
  final child = FnLower(f.prog, f.unit, out, cells: const {}, assigned: const {});
  child.cur = child.newBlock();
  final params = orderedParams(m);
  final args = <int>[];
  for (var i = 0; i < params.length; i++) {
    final p = params[i];
    final l = child.local(p.name ?? '', p.type);
    out.params.add(Param(p.name ?? '', typeId(p.type), typeClass(p.type), displayType(p.type)));
    // the place of the parameter in the file of the method too, so that the places of one function are of one file
    final pfrag = p.firstFragment;
    child.emit('param', dsts: [l], at: declUnit == null ? at : declUnit.at(pfrag.nameOffset ?? pfrag.offset), more: {'index': i});
    args.add(l);
  }
  // typed with the class of the method, so that the receiver is an object (a pointer): the closure captures the object itself, and what
  // the method writes through it is written to the object that the tear-off was made of
  final recv = child.local('', decl is InterfaceElement ? decl.thisType : null);
  child.captures.add(thisKey);
  child.captureLocal[thisKey] = recv;
  child.vars[thisKey] = recv;
  // the function is one for the method and [cls] (boundDone), shared by every tear-off of them: the candidates are made from
  // [cls], not from the receiver of the tear-off that came first
  // the call has no place in the source, as the one of a wrapper of Go: the source writes the call of the value, not this one
  final r = _call(child, m, recv, args, null, n, Pos.none, recvClass: cls, inTearOff: true);
  child.ret([r], Pos.none);
  child.finishCaptures();
  f.prog.out.func(out);
  return id;
}

int _globalLoad(FnLower f, Element variable, DartType? t, Pos at) {
  final name = symbolOf(variable);
  f.prog.noteGlobal(name, typeId(t), Pos.none);
  _lazyInitCall(f, variable, at);
  final d = f.tmp(t);
  // a variable whose value the analyzer knows (a `const`, never one that can be assigned) says it: the engine knows that
  // an argument read from it is not null
  final value = variable is VariableElement ? FnLower._literalOf(variable.computeConstantValue()) : null;
  f.emit('global_load', dsts: [d], at: at, more: {'global': name, if (value != null) 'const': value});
  return d;
}

void globalStore(FnLower f, Element variable, int value, Pos at) => _globalStore(f, variable, value, at);

void _globalStore(FnLower f, Element variable, int value, Pos at) {
  final name = symbolOf(variable);
  f.prog.noteGlobal(name, '', Pos.none);
  f.emit('global_store', args: [value], at: at, more: {'global': name});
}

// --- calls ----------------------------------------------------------------

/// The arguments in the order of the parameters of the callee; what the call
/// leaves out is nil. Evaluated in the order of the source.
(List<int>, List<AstNode?>) _arguments(FnLower f, ExecutableElement? callee, ArgumentList list) {
  final params = callee == null ? const <FormalParameterElement>[] : orderedParams(callee);
  final slots = List<int?>.filled(params.length > list.arguments.length ? params.length : list.arguments.length, null);
  final nodes = List<AstNode?>.filled(slots.length, null);
  var next = 0;
  for (final a in list.arguments) {
    final x = a.argumentExpression;
    final v = lowerExpr(f, x);
    var idx = -1;
    final p = a.correspondingParameter?.baseElement;
    if (p != null) idx = params.indexOf(p);
    if (idx < 0) {
      while (next < slots.length && slots[next] != null) {
        next++;
      }
      idx = next;
    }
    if (idx < slots.length) {
      slots[idx] = v;
      nodes[idx] = x;
    }
  }
  final at = f.unit.at(list.offset);
  return ([for (final s in slots) s ?? f.nilConst(at)], nodes);
}

/// The names of the named parameters that the arguments are for, parallel to them ("" for a positional one):
/// a rule that says `named: kind` finds the argument by it. Null when the callee has no named parameter.
List<String>? _argNames(ExecutableElement? callee, int n, {bool recv = false}) {
  if (callee == null) return null;
  final params = orderedParams(callee);
  if (!params.any((p) => p.isNamed)) return null;
  return [
    if (recv) '',
    for (var i = 0; i < n; i++) i < params.length && params[i].isNamed ? (params[i].name ?? '') : '',
  ];
}

/// The mixin whose body [n] is in, if any.
InterfaceElement? _enclosingMixin(AstNode n) {
  for (AstNode? x = n; x != null; x = x.parent) {
    if (x is MixinDeclaration) return x.declaredFragment?.element;
    if (x is ClassDeclaration || x is EnumDeclaration || x is ExtensionDeclaration || x is ExtensionTypeDeclaration) return null;
  }
  return null;
}

/// Reports whether a read of the elements of a value of the static class [cls] may run a body of the program: a class of
/// its own that is a List and inherits `add` keeps the elements where its `[]` and `iterator` read them, and an extension
/// type that is a List reads them from the list that it wraps, which is another object than the type's own.
bool _readsOwnElements(FnLower f, InterfaceElement cls) {
  if (cls is ExtensionTypeElement || f.prog.hasExtensionSubtype(cls)) return true;
  // a class with no `[]` of its own (Iterable) may be a list of the program, whose `first` or `toList` run its `[]`
  final index = lookUpMethod(cls.thisType, '[]') ?? cls.library.typeProvider.listElement.getMethod('[]');
  return index != null && f.prog.candidates(index, cls).isNotEmpty || _spreadGetter(f, cls.thisType, 'iterator') != null;
}

/// Emits a call. [base] is the receiver of an instance method. [inTearOff] says that the call is the one inside the function of
/// a tear-off ([_boundMethod]): the receiver that [n] writes is not the receiver of this call.
int _call(FnLower f, ExecutableElement callee, int? base, List<int> args, DartType? resultType, AstNode n, Pos at,
    {bool isGetter = false, ArgumentList? argList, List<AstNode?> slots = const [], InterfaceElement? recvClass, bool inTearOff = false}) {
  final el = callee.baseElement;
  final sym = symbolOf(el);
  final isMethod = el.enclosingElement is InterfaceElement && !el.isStatic && el is! ConstructorElement;
  // an extension member is a function that takes the receiver first
  final isExt = el.enclosingElement is ExtensionElement && !el.isStatic;
  final recv = isMethod || isExt ? (base ?? f.readVar(thisKey, null, at)) : null;
  final d = f.tmp(resultType);
  final Pos pos = argList == null ? at : f.unit.callPos(n, argList, slots);
  final all = [if (recv != null) recv, ...args];
  final callee_ = <String, Object?>{};
  // super calls and the like are static; the others go through the receiver
  // `super.m()`, `super.x`, `super.x = v`, `super + o`, `super[i]` and `super[i] = v` run the member of the direct superclass: not the ones that a subclass (this
  // one, for example) overrides it with, which is what a dynamic call would also reach
  final isSuper = (n is MethodInvocation && n.target is SuperExpression) ||
      (n is PropertyAccess && n.target is SuperExpression) ||
      (n is BinaryExpression && n.leftOperand is SuperExpression) ||
      (n is IndexExpression && n.target is SuperExpression);
  final cls = isMethod ? (recvClass ?? _staticReceiverClass(el, _receiverTypeOf(n)) ?? el.enclosingElement as InterfaceElement) : null;
  // `super.m()` in the body of a mixin runs what comes next in the order in which each class applies the mixin
  final superMixin = isSuper && isMethod ? _enclosingMixin(n) : null;
  final superRes = superMixin == null ? null : f.prog.superCandidates(superMixin, el);
  final superCands = superRes?.ids ?? const <String>[];
  // A member of a class of the project that has one candidate is called directly (a closed world: see Program.singleRootCandidate)
  final single = isMethod && !isSuper ? f.prog.singleRootCandidate(el, cls!) : null;
  if (single != null) {
    callee_
      ..['kind'] = 'static'
      ..['func'] = single
      ..['symbol'] = sym
      ..['recv'] = true
      ..['closed_world'] = true;
    if (f.prog.closedWorldDoubt) callee_['closed_world_doubt'] = true;
  } else if (superCands.length == 1 && !superRes!.unresolved && f.prog.rootClasses.contains(classKey(superMixin!)) && f.prog.bodies.contains(superCands.single)) {
    // every application of a mixin of the project is read (a closed world, as for singleRootCandidate): one next member is the callee
    callee_
      ..['kind'] = 'static'
      ..['func'] = superCands.single
      ..['symbol'] = sym
      ..['recv'] = true
      ..['closed_world'] = true;
    if (f.prog.closedWorldDoubt) callee_['closed_world_doubt'] = true;
  } else if (superCands.isNotEmpty) {
    callee_
      ..['kind'] = 'dynamic'
      ..['symbol'] = sym
      ..['candidates'] = superCands;
  } else if (superMixin != null && superRes!.unresolved) {
    // every application has no next member that is read: the member of the `on` type is not certain either, so the call is dynamic
    final own = funcId(el);
    callee_
      ..['kind'] = 'dynamic'
      ..['symbol'] = sym
      ..['candidates'] = f.prog.bodies.contains(own) ? [own] : <String>[];
  } else if (isMethod && !isSuper) {
    callee_
      ..['kind'] = 'dynamic'
      ..['symbol'] = sym
      ..['candidates'] = f.prog.candidates(el, cls);
    _noteInherit(f, callee_, memberKey(el.baseElement), el.library);
  } else {
    callee_
      ..['kind'] = 'static'
      ..['func'] = funcId(el)
      ..['symbol'] = sym;
    if (isMethod || isExt) callee_['recv'] = true;
  }
  // which member a call on `super` runs is decided by where it is written, not by the class of `this`
  if (callee_['kind'] == 'dynamic' && (isSuper || _otherSuperForm(n))) callee_['super'] = true;
  final names = _argNames(el, args.length, recv: recv != null);
  // `l.add(x)` of a function or of an object puts it in the collection as an element, as `[x]` does: the loop, the callbacks and the
  // `[i]` that read the elements (`[]`) must find a function value, and a write through an element must reach the object that was added
  // (`xs.add(a); xs[0].f = v` is a write to a.f). The call says which argument is put (`held_arg`), so that the engine copies it into the
  // elements field by field, and does not move it to the collection as a whole, as the model of the method does: that would read
  // every field of it from every field of an element. A call that may run a body of the program, or whose receiver may be a class of the program that reads its elements
  // with bodies of its own, does not say it: what such a class keeps is not known to be the value that was given. A value of another kind (a string, a number) is only the model's: a write of every added value
  // to the element cell would make the elements of the lists of such values imprecise (`names.add(m)` of a list that an element of a list holds).
  var held = 0;
  final put = _elementPuts[sym];
  if (put != null && recv != null && put < args.length && const {'func', 'pointer'}.contains(f.out.locals[args[put]].cls)) {
    f.emit('index_store', args: [recv, f.constant('int', '0', null, pos), args[put]], at: pos);
    if (((callee_['candidates'] as List?)?.isEmpty ?? true) && !_readsOwnElements(f, cls!)) held = put + 1;
  }
  // a request taken out of a server (`await web.first`) is one that the handler of `listen` is given
  // (not inside a tear-off: that function is shared by the receivers of every type, so the type of one must not be written on it)
  final received = inTearOff ? null : FnLower.receivedByMember(el, _receiverTypeOf(n));
  // `l.first`, `l.toList()`: the engine reads the elements out (elemsout.dart), when no body of the program
  // may run instead
  final out = isMethod || isExt ? _elemsOut[sym] : null;
  final owner = cls ?? _iterableClass(_receiverTypeOf(n));
  final readOut = out != null && recv != null && !isSuper && owner != null && _holdsObjects(out, resultType) && (!sym.startsWith('dart:core#Map.') || _copiesEntries(f, _receiverTypeOf(n))) && ((callee_['candidates'] as List?)?.isEmpty ?? true) && !_readsOwnElements(f, owner);
  // `l.map(f)`: what `f` returns is an element of the result, when no body of the program may run instead
  final mapped = isMethod && !isSuper && _mappingMembers.contains(sym) && ((callee_['candidates'] as List?)?.isEmpty ?? true) && _holdsObjects(_Out.copy, resultType);
  // `o.addAll(m)`: the entries of m are put in o, each at its own key
  final list = argList?.arguments;
  final entries = sym == 'dart:core#Map.addAll' && !isSuper && recv != null && ((callee_['candidates'] as List?)?.isEmpty ?? true) && list != null && list.length == 1 && _copiesEntries(f, list.first.argumentExpression.staticType) && _copiesEntries(f, _receiverTypeOf(n));
  final instr = f.emit('call', dsts: [d], args: all, at: pos, more: {'callee': callee_, if (names != null) 'arg_names': names, if (received != null) 'type': typeId(received), if (held > 0) 'held_arg': held, if (readOut) 'elems': out.name, if (mapped) 'elems': 'mapped', if (entries) 'elems': 'entries'});
  f._lastCall = instr;
  // the call ends its block inside a try: what follows it (the copies below) is in the next block
  f.mayThrow();
  // `l.removeLast()` and `l.removeAt(i)` hand out the element itself, so `xs.removeLast().f = v` writes to the object that was added.
  // The element read replaces the result, as `xs[0]` reads it (any element): the model's flow of the list as a whole to the result would
  // reach the fields of the element that were never tainted. Only for an object: a value (a number, a string) has no storage to share, and
  // the read would only add the note that the elements of the container are not told apart to a result that was exact (bench-std: List.removeLast).
  if ((sym == 'dart:core#List.removeLast' || sym == 'dart:core#List.removeAt') && recv != null && typeClass(resultType) == 'pointer') {
    final e = f.tmp(resultType);
    f.emit('index_load', dsts: [e], args: [recv, f.constant('int', '0', null, pos)], at: pos);
    f.emit('copy', dsts: [d], args: [e], at: pos);
  }
  return d;
}

/// The methods that put one of their arguments in the collection as an element, with the place of that argument. `addAll` is not one:
/// it puts the elements of its argument, not the argument.
const _elementPuts = {
  'dart:core#List.add': 0,
  'dart:core#List.insert': 1,
  'dart:core#Set.add': 0,
  'dart:collection#Queue.add': 0,
  'dart:collection#Queue.addFirst': 0,
  'dart:collection#Queue.addLast': 0,
};

int _methodInvocation(FnLower f, MethodInvocation e) {
  final el = e.methodName.element;
  final at = f.pos(e, e.argumentList.leftParenthesis.offset);
  // a method of a value whose type says nothing about it (dynamic), or `f.call(x)` / `f?.call(x)` of a
  // function value: the receiver is what is called, or holds the member that is
  final target = e.target;
  if (el == null && target != null) {
    final base = lowerExpr(f, target);
    if (e.methodName.name == 'call') return _callValue(f, base, e.argumentList, e, e.staticType);
    // the arguments in the order of the source
    final pos = <int>[];
    final named = <String, int>{};
    for (final a in e.argumentList.arguments) {
      final v = lowerExpr(f, a.argumentExpression);
      if (a is NamedArgument) {
        named[a.name.lexeme] = v;
      } else {
        pos.add(v);
      }
    }
    final names = named.keys.toList()..sort();
    final lib = f.unit.unit.declaredFragment?.element;
    final receivers = dynamicReceiverClasses(target);
    final cands = f.prog.dynamicCandidates(e.methodName.name, pos.length, names, lib, receivers);
    final d = f.tmp(e.staticType);
    final modelArgs = [base, ...pos, for (final n in names) named[n]!];
    final model = {
      'callee': {'kind': 'static', 'symbol': 'dart:core#dynamic.invoke'}
    };
    if (cands.isEmpty) {
      // what the method is, is not known: what it returns is taken to come from the receiver and the arguments
      f._lastCall = f.emit('call', dsts: [d], args: modelArgs, at: at, more: model);
      f.mayThrow();
    } else {
      // the methods of that name that take these arguments, whatever the class: nothing says what the receiver is. The call
      // has no model (what it returns is what they return), where `dynamic.invoke` says it comes from the arguments.
      // The named arguments of the call are laid out for each candidate by the names of its own named parameters, so the
      // candidates that have the same ones are one call; a parameter that the call does not pass is nil.
      final at0 = f.unit.at(e.argumentList.offset);
      final groups = <String, List<MethodImpl>>{};
      for (final c in cands) {
        final key = names.isEmpty ? '' : orderedParams(c.el as ExecutableElement).where((p) => p.isNamed).map((p) => p.name).join(',');
        (groups[key] ??= []).add(c);
      }
      final calls = <Instr>[];
      final sdk = receivers == null;
      // One group of a receiver whose class is known is the one thing that runs: its result is the value.
      final alone = groups.length == 1 && !sdk;
      int callGroup(List<MethodImpl> group) {
        final args = [base, ...pos];
        final argNames = ['', for (var i = 0; i < pos.length; i++) ''];
        if (names.isEmpty) {
          // what a candidate takes and the call leaves out is nil
          final most = group.fold<int>(0, (m, c) => c.el!.formalParameters.length > m ? c.el!.formalParameters.length : m);
          while (args.length - 1 < most) {
            args.add(f.nilConst(at0));
          }
        } else {
          final first = orderedParams(group.first.el as ExecutableElement);
          for (final p in first.where((p) => p.isNamed)) {
            args.add(named[p.name] ?? f.nilConst(at0));
            argNames.add(p.name ?? '');
          }
        }
        final r = alone ? d : f.tmp(e.staticType);
        final instr = f.emit('call', dsts: [r], args: args, at: at, more: {
          'callee': _noteInherit(f, {'kind': 'dynamic', 'symbol': 'dart:core#dynamic.${e.methodName.name}', 'candidates': [for (final c in group) c.id]}, e.methodName.name, f.unit.unit.declaredFragment?.element),
          if (names.isNotEmpty) 'arg_names': argNames
        });
        f._lastCall = instr;
        calls.add(instr);
        f.mayThrow();
        return r;
      }

      if (alone) return callGroup(groups.values.first);
      // Each group may be the one that runs. A receiver whose class is not known may also be a value of the SDK
      // (`data['items'].map(f)`), which no candidate is a method of: what it returns is also taken to come from the receiver and
      // the arguments, as for a name that no method has.
      final out = _either(f, e.methodName.name, e.staticType, at, [
        for (final group in groups.values) () => callGroup(group),
        if (sdk)
          () {
            final dm = f.tmp(e.staticType);
            calls.add(f.emit('call', dsts: [dm], args: modelArgs, at: at, more: model));
            f.mayThrow();
            return dm;
          },
      ]);
      // `await d.m(x)`: each of the calls is awaited
      f._lastDynCalls = (result: out, calls: calls);
      return out;
    }
    return d;
  }
  // a function held in a variable
  if (el == null || _isLocal(el) || el is VariableElement) {
    final fn = e.target == null ? lowerExpr(f, e.methodName) : lowerExpr(f, e.function);
    return _callValue(f, fn, e.argumentList, e, e.staticType);
  }
  if (el is LocalFunctionElement) {
    final fn = f.readVar(el.baseElement, e.staticType, at);
    return _callValue(f, fn, e.argumentList, e, e.staticType);
  }
  if (el is! ExecutableElement) {
    return _callValue(f, lowerExpr(f, e.methodName), e.argumentList, e, e.staticType);
  }
  int? base;
  final t = e.target;
  if (t == null) {
    // a section of a cascade works on its target; a call that has no target and is not a section is a
    // call of this (`..write(_header())`: _header is a method of the class around, not of the buffer)
    base = e.isCascaded ? f.cascade : null;
  } else if (t is SimpleIdentifier && (t.element is PrefixElement || t.element is InterfaceElement || t.element is ExtensionElement)) {
    base = null;
  } else if (t is SuperExpression) {
    base = f.readVar(thisKey, null, at);
  } else {
    base = lowerExpr(f, t);
  }
  final (args, nodes) = _arguments(f, el, e.argumentList);
  final result = _call(f, el, base, args, e.staticType, e, at, argList: e.argumentList, slots: nodes);
  return result;
}

/// The forms of a call on `super` that [_call] does not route as one: `-super`, `super()`, `super.x = v`, `super.x += v`
/// (and `??=`, `++`, `--`) and `super[i] += v`. The operator of a compound assignment is taken with them, which only
/// leaves it undecided.
bool _otherSuperForm(AstNode n) {
  bool member(Expression e) => e is PropertyAccess && e.target is SuperExpression || e is IndexExpression && e.target is SuperExpression;
  return switch (n) {
    FunctionExpressionInvocation() => n.function is SuperExpression,
    AssignmentExpression() => member(n.leftHandSide),
    PrefixExpression() => n.operand is SuperExpression || member(n.operand),
    PostfixExpression() => member(n.operand),
    _ => false,
  };
}

/// The receiver that the call [n] of an instance member is made on, as the source writes it: the target of a method, a
/// getter or a setter (`x.m()`, `x.g`, `x.s = v`, the target of a cascade for a section of it), the left operand of an
/// operator, the operand of a prefix operator, the target of an index. Null when there is none (a member of `this`
/// called by its name, a compound assignment, a pattern: see [_receiverTypeOf]).
Expression? _receiverOf(AstNode n) => switch (n) {
      MethodInvocation() => n.realTarget,
      PropertyAccess() => n.realTarget,
      PrefixedIdentifier() => n.prefix,
      BinaryExpression() => n.leftOperand,
      PrefixExpression() => n.operand,
      PostfixExpression() => n.operand,
      IndexExpression() => n.realTarget,
      _ => null,
    };

/// The static type of the receiver of the call [n] of an instance member: of the expression [_receiverOf] gives (not `this`
/// or `super`), and where the source writes no receiver: the value that the operator of a compound assignment is called on
/// (`a.x += b`: the type that `a.x` reads), the matched value of a relational pattern (`case < c`), the type of an object
/// pattern for the getter of one of its fields (`case MA(name: var n)`). Null otherwise.
DartType? _receiverTypeOf(AstNode n) {
  switch (n) {
    case AssignmentExpression():
      return n.readType;
    case RelationalPattern():
      return n.matchedValueType;
    case PatternField(parent: ObjectPattern(:final type)):
      return type.type;
  }
  final target = _receiverOf(n);
  if (target == null || target is SuperExpression || target is ThisExpression) return null;
  return target.staticType;
}

/// The class that the static type [type] of the receiver names, when the instance member [el] is a member of it
/// (declared by it or inherited, a mixin's included): the candidates of a call are then the subtypes of that class, not
/// of the class that declares the member (`ma.who()` with `MA = Mid with A` does not reach `B.who`; the same for a
/// getter, a setter, an operator and a section of a cascade). Null otherwise (no receiver, `super`, a type that is not a
/// class, an extension type): the declaring class is used.
InterfaceElement? _staticReceiverClass(ExecutableElement el, DartType? type) {
  final decl = el.enclosingElement;
  if (decl is! InterfaceElement || el.isStatic || el is ConstructorElement) return null;
  if (type is! InterfaceType) return null;
  final cls = type.element;
  if (cls is ExtensionTypeElement) return null;
  final declKey = classKey(decl);
  if (classKey(cls) == declKey) return null;
  if (!cls.allSupertypes.any((s) => classKey(s.element) == declKey)) return null;
  return cls;
}

/// Puts in [callee] of a dynamic call which of its candidates the classes run that declare no method [name].
/// [library] is the one the name is of, which tells one private name from another.
Map<String, Object?> _noteInherit(FnLower f, Map<String, Object?> callee, String name, LibraryElement? library) {
  final inherit = f.prog.inheritedCandidates((callee['candidates'] as List).cast<String>(), name, library);
  if (inherit.isNotEmpty) callee['inherit'] = inherit;
  return callee;
}

/// `.make(3)`: a static method (or a constructor) of the type the context asks for.
int _dotShorthandInvocation(FnLower f, DotShorthandInvocation e) {
  final el = e.memberName.element;
  final at = f.pos(e, e.argumentList.leftParenthesis.offset);
  if (el is ConstructorElement) return _constructorCall(f, el, e.argumentList, e, e.staticType, at, creates: true);
  if (el is! ExecutableElement) {
    for (final a in e.argumentList.arguments) {
      lowerExpr(f, a.argumentExpression);
    }
    return f.nilConst(at);
  }
  final (args, nodes) = _arguments(f, el, e.argumentList);
  return _call(f, el, null, args, e.staticType, e, at, argList: e.argumentList, slots: nodes);
}

/// `.new(3)`, `.named(3)`.
int _dotShorthandConstructor(FnLower f, DotShorthandConstructorInvocation e) {
  final at = f.pos(e, e.argumentList.leftParenthesis.offset);
  final ctor = e.constructorName.element;
  if (ctor is! ConstructorElement) {
    for (final a in e.argumentList.arguments) {
      lowerExpr(f, a.argumentExpression);
    }
    return f.nilConst(at);
  }
  return _constructorCall(f, ctor, e.argumentList, e, e.staticType, at, creates: true);
}

int _functionInvocation(FnLower f, FunctionExpressionInvocation e) {
  final fn = lowerExpr(f, e.function);
  // An instance of a class that has a `call` method is called like a function: `r(x)` is `r.call(x)` (a language rule,
  // and the static type names the method). The analyzer gives the method as the element of the invocation; a function
  // value has none (and a dynamic one is not known statically): they stay a call of a value.
  final el = e.element;
  if (el is MethodElement && el.name == 'call') {
    final at = f.pos(e, e.argumentList.leftParenthesis.offset);
    final (args, nodes) = _arguments(f, el, e.argumentList);
    return _call(f, el, fn, args, e.staticType, e, at, argList: e.argumentList, slots: nodes);
  }
  return _callValue(f, fn, e.argumentList, e, e.staticType);
}

int _callValue(FnLower f, int fn, ArgumentList list, AstNode n, DartType? t) {
  final args = <int>[];
  final nodes = <AstNode?>[];
  for (final a in list.arguments) {
    final x = a.argumentExpression;
    args.add(lowerExpr(f, x));
    nodes.add(x);
  }
  final d = f.tmp(t);
  final pos = f.unit.callPos(n, list, nodes);
  // the static type of what is called (a generic one is instantiated here, and has no key: functypes.dart)
  final type = f.prog.funcTypes.called(n is InvocationExpression ? n.staticInvokeType : null, f.unit.unit.declaredFragment?.element);
  final instr = f.emit('call', dsts: [d], args: [fn, ...args], at: pos, more: {
    'callee': {'kind': 'value', if (type != null) 'func_type': type}
  });
  f._lastCall = instr;
  f.mayThrow();
  return d;
}

int _creation(FnLower f, InstanceCreationExpression e) {
  final ctor = e.constructorName.element;
  final at = f.pos(e, e.argumentList.leftParenthesis.offset);
  if (ctor == null) {
    // a constructor that does not resolve: what it makes is not known (said), and is taken to come from the
    // arguments, as the result of a method that is not known is (more than the truth, never less)
    final args = <int>[];
    for (final a in e.argumentList.arguments) {
      args.add(lowerExpr(f, a.argumentExpression));
    }
    final d = f.tmp(e.staticType);
    f.emit('unsupported', dsts: [d], args: args, at: at, more: {'reason': 'a constructor that does not resolve: ${e.constructorName.toSource()}'});
    return d;
  }
  return _constructorCall(f, ctor, e.argumentList, e, e.staticType, at, creates: true);
}

/// The call of a constructor (the same for `new C(...)`, a shorthand, and the
/// `super(...)` of another constructor).
int constructorCall(FnLower f, ConstructorElement ctor, ArgumentList list, AstNode n, DartType? t, Pos at,
        {Map<FormalParameterElement, FormalParameterElement>? passed, Pos? passedAt}) =>
    _constructorCall(f, ctor, list, n, t, at, passed: passed, passedAt: passedAt);

/// [creates]: the call is an expression that makes an object (not `super(...)` or `this.named(...)`, whose object is
/// of the class that is being constructed).
/// [passed]: the parameters of [ctor] that the constructor being lowered gets as super parameters;
/// they fill the places that the arguments of the call leave out.
int _constructorCall(FnLower f, ConstructorElement ctor, ArgumentList list, AstNode n, DartType? t, Pos at,
    {Map<FormalParameterElement, FormalParameterElement>? passed, Pos? passedAt, bool creates = false}) {
  var (args, nodes) = _arguments(f, ctor, list);
  // `factory A(x) = B;` makes what B makes (the factory has no body but the call): the call goes to B, at the call of the factory
  // (only when the code of the target is here, and the factory is the project's: a factory of the SDK or of a dependency that redirects into a
  // private class, `Uri(...)`, stays the call that the models name; its own body goes on to the target)
  final target = _redirectTarget(ctor);
  if (target != null && passed == null && ctor.library.uri.scheme != 'dart' && !f.prog.depFiles.contains(ctor.firstFragment.libraryFragment.source.fullName) && f.prog.ctorsOut.contains(funcId(target))) {
    args = _redirectedArguments(f, ctor, target, args, at);
    ctor = target;
  }
  if (passed != null && passed.isNotEmpty) {
    final params = orderedParams(ctor);
    for (var i = 0; i < params.length && i < args.length; i++) {
      final mine = passed[params[i].baseElement];
      if (mine != null && nodes[i] == null) args[i] = f.readVar(mine.baseElement, mine.type, passedAt ?? at);
    }
  }
  final d = f.tmp(t);
  final pos = f.unit.callPos(n, list, nodes);
  final sym = symbolOf(ctor);
  final names = _argNames(ctor, args.length);
  final makes = creates ? madeClass(ctor) : null;
  // `List.of(l)`: the engine reads the elements out (elemsout.dart)
  final node = (_copyingConstructors.contains(sym) || _entryConstructors.contains(sym)) && nodes.isNotEmpty ? nodes[0] : null;
  final from = node is Expression ? node.staticType : null;
  final owner = _iterableClass(from);
  final readOut = _copyingConstructors.contains(sym) && owner != null && _holdsObjects(_Out.copy, t) && !_readsOwnElements(f, owner);
  final instr = f.emit('call', dsts: [d], args: args, at: pos, more: {
    'callee': {'kind': 'static', 'func': funcId(ctor), 'symbol': sym, if (makes != null) 'makes': makes},
    if (names != null) 'arg_names': names,
    if (readOut) 'elems': _Out.copy.name,
    if (_entryConstructors.contains(sym) && _copiesEntries(f, from) && _copiesEntries(f, t)) 'elems': 'entries',
    if (_mappingMembers.contains(sym) && _holdsObjects(_Out.copy, t)) 'elems': 'mapped',
  });
  f._lastCall = instr;
  f.mayThrow();
  return d;
}

/// The class that a call of [ctor] makes an object of, exactly (ir.Callee.Makes): the class of a generative constructor.
/// Null for a factory, which may return any subtype, and for what makes no object of its own (an extension type).
String? madeClass(ConstructorElement ctor) {
  final cls = ctor.enclosingElement;
  return !ctor.isFactory && (cls is ClassElement || cls is EnumElement) ? typeId(cls.thisType) : null;
}

/// The constructor that the factory [ctor] redirects to (`factory A(x) = B;`), through the ones that redirect again; null for one that does not.
ConstructorElement? _redirectTarget(ConstructorElement ctor) {
  var c = ctor;
  for (var i = 0; i < 16; i++) {
    final next = c.redirectedConstructor;
    if (!c.isFactory || next == null) return identical(c, ctor) ? null : c;
    c = next.baseElement;
  }
  return null;
}

/// The arguments of a call of the factory [from], as the constructor [to] that it redirects to takes them: by place when both take as many, else by name
/// (what the factory itself does when it is called: `_redirectFactory`).
List<int> _redirectedArguments(FnLower f, ConstructorElement from, ConstructorElement to, List<int> args, Pos at) {
  final mine = orderedParams(from).toList();
  final theirs = orderedParams(to).toList();
  final out = <int>[];
  for (var i = 0; i < theirs.length; i++) {
    var j = -1;
    if (mine.length == theirs.length) {
      j = i;
    } else {
      for (var k = 0; k < mine.length; k++) {
        if (mine[k].name == theirs[i].name) j = k;
      }
    }
    out.add(j >= 0 && j < args.length ? args[j] : f.nilConst(at));
  }
  return out;
}

// --- operators ------------------------------------------------------------

int _binary(FnLower f, BinaryExpression e) {
  final op = e.operator.type;
  if (op == TokenType.AMPERSAND_AMPERSAND || op == TokenType.BAR_BAR) {
    final t = f.newBlock();
    final fl = f.newBlock();
    final join = f.newBlock();
    final r = f.local('', null);
    f.out.locals[r] = Local('', 'dart:core#bool', 'bool');
    f.cond(e, t, fl);
    f.cur = t;
    f.emit('const', dsts: [r], more: {
      'const': {'kind': 'bool', 'value': 'true'}
    });
    f.jump(join);
    f.cur = fl;
    f.emit('const', dsts: [r], more: {
      'const': {'kind': 'bool', 'value': 'false'}
    });
    f.jump(join);
    f.cur = join;
    return r;
  }
  if (op == TokenType.QUESTION_QUESTION) {
    final l = lowerExpr(f, e.leftOperand);
    final r = f.tmp(e.staticType);
    f.emit('copy', dsts: [r], args: [l], at: f.pos(e));
    final nilc = f.nilConst(f.pos(e));
    final isNull = f.local('', null);
    f.out.locals[isNull] = Local('', 'dart:core#bool', 'bool');
    f.emit('binop', dsts: [isNull], args: [l, nilc], at: f.pos(e), more: {'operator': '=='});
    final rhs = f.newBlock();
    final join = f.newBlock();
    f.branch(isNull, rhs, join, f.pos(e));
    f.cur = rhs;
    final v = lowerExpr(f, e.rightOperand);
    f.emit('copy', dsts: [r], args: [v], at: f.pos(e));
    f.jump(join);
    f.cur = join;
    return r;
  }
  final l = lowerExpr(f, e.leftOperand);
  final r = lowerExpr(f, e.rightOperand);
  // an operator that the code defines is a call of its body
  final m = e.element ?? _dynamicEquals(e);
  // `x == null` and `null != x` call no `==` (the language compares to null itself), whoever defines it: a `binop`
  final toNull = (op == TokenType.EQ_EQ || op == TokenType.BANG_EQ) && (e.leftOperand is NullLiteral || e.rightOperand is NullLiteral);
  if (m != null && !toNull && (_hasBodyHere(f, m) || _overriddenHere(f, m, e))) {
    final res = _call(f, m, l, [r], e.staticType, e, f.pos(e, e.operator.offset));
    if (op != TokenType.BANG_EQ) return res;
    // `a != b` is `!(a == b)`, and the element of it is the `==`: the call holds when they are equal
    final d = f.tmp(e.staticType);
    f.emit('unop', dsts: [d], args: [res], at: f.pos(e, e.operator.offset), more: {'operator': '!'});
    return d;
  }
  final d = f.tmp(e.staticType);
  f.emit('binop', dsts: [d], args: [l, r], at: f.pos(e, e.operator.offset), more: {'operator': e.operator.lexeme});
  return d;
}

/// `d == x` and `d != x` of a `dynamic` `d`: the `==` of Object, which every value has (the analyzer names no element for it).
ExecutableElement? _dynamicEquals(BinaryExpression e) {
  final op = e.operator.type;
  if (op != TokenType.EQ_EQ && op != TokenType.BANG_EQ) return null;
  if (e.leftOperand.staticType is! DynamicType) return null;
  final lib = e.thisOrAncestorOfType<CompilationUnit>()?.declaredFragment?.element.library;
  return lib?.typeProvider.objectType.element.getMethod('==');
}

/// Whether the `==` that the SDK (or a dependency that has no body here) declares, as the static type of the left operand
/// names it, is overridden by code of the program: `Object o; o == p` runs `P.==` when `o` is a `P`, so it is a call with
/// the overrides as its candidates (the SDK's own body is not one: it would add a candidate to every call of a member of `Object` and gain nothing, since the model and `dynamic_dispatch` already cover it). The caller leaves out a comparison to
/// the literal `null`, which calls no `==` (the language compares to null itself).
///
/// Only `==`: another operator of the SDK (`List.+`, `int.+`) stays a `binop` even when a class of the program overrides it. The
/// model knows no row for it, so a call would have no flow, and the `binop` is what carries the operands to the result (the
/// overrides are not candidates then; a class of the program that overrides `+` of a list is rare). The answer is kept for
/// each (operator, class), so that the classes are not all looked through at each use of an operator.
/// [n] is the call (a binary expression, a relational pattern) whose receiver [_receiverTypeOf] gives.
bool _overriddenHere(FnLower f, ExecutableElement m, AstNode n) {
  if (m.name != '==' || m.enclosingElement is! InterfaceElement || m.isStatic) return false;
  final cls = _staticReceiverClass(m, _receiverTypeOf(n)) ?? m.enclosingElement as InterfaceElement;
  return f.prog.overriddenEq.putIfAbsent('${funcId(m.baseElement)}|${classKey(cls)}', () => f.prog.candidates(m, cls).isNotEmpty);
}

/// Whether the method is one that the program has a body for (an operator of
/// the project, not `int.+`).
bool _hasBodyHere(FnLower f, ExecutableElement m) => f.prog.bodies.contains(funcId(m));

/// `v + 1` of `++v`, `v++` (`-` for `--`): a call of the `+` that the code defines on the operand (`p++` on a `P` that has `operator +`;
/// [m] is that operator), a `binop` otherwise.
int _step(FnLower f, Expression e, ExecutableElement? m, int v, int one, TokenType op) {
  if (m != null && _hasBodyHere(f, m)) return _call(f, m, v, [one], e.staticType, e, f.pos(e));
  final d = f.tmp(e.staticType);
  f.emit('binop', dsts: [d], args: [v, one], at: f.pos(e), more: {'operator': op == TokenType.PLUS_PLUS ? '+' : '-'});
  return d;
}

int _prefix(FnLower f, PrefixExpression e) {
  final op = e.operator.type;
  if (op == TokenType.PLUS_PLUS || op == TokenType.MINUS_MINUS) {
    final v = lowerExpr(f, e.operand);
    final one = f.constant('int', '1', null, f.pos(e));
    final d = _step(f, e, e.element, v, one, op);
    lowerAssign(f, e.operand, d);
    return d;
  }
  final v = lowerExpr(f, e.operand);
  final m = e.element;
  if (m != null && _hasBodyHere(f, m)) return _call(f, m, v, const [], e.staticType, e, f.pos(e));
  final d = f.tmp(e.staticType);
  f.emit('unop', dsts: [d], args: [v], at: f.pos(e), more: {'operator': e.operator.lexeme});
  return d;
}

int _postfix(FnLower f, PostfixExpression e) {
  final op = e.operator.type;
  if (op == TokenType.PLUS_PLUS || op == TokenType.MINUS_MINUS) {
    final v = lowerExpr(f, e.operand);
    final one = f.constant('int', '1', null, f.pos(e));
    final d = _step(f, e, e.element, v, one, op);
    lowerAssign(f, e.operand, d);
    return v;
  }
  // x! : the value itself
  return lowerExpr(f, e.operand);
}

int _conditional(FnLower f, ConditionalExpression e) {
  final t = f.newBlock();
  final fl = f.newBlock();
  final join = f.newBlock();
  final r = f.tmp(e.staticType);
  f.cond(e.condition, t, fl);
  f.cur = t;
  var v = lowerExpr(f, e.thenExpression);
  f.emit('copy', dsts: [r], args: [v], at: f.pos(e));
  f.jump(join);
  f.cur = fl;
  v = lowerExpr(f, e.elseExpression);
  f.emit('copy', dsts: [r], args: [v], at: f.pos(e));
  f.jump(join);
  f.cur = join;
  return r;
}

int _await(FnLower f, AwaitExpression e) {
  final v = lowerExpr(f, e.expression);
  final last = f._lastCall;
  if (last != null && (last['dsts'] as List?)?.first == v) last['await'] = true;
  // the calls of a dynamic receiver that met in v: v is not the result of any one of them
  final dyn = f._lastDynCalls;
  if (dyn != null && dyn.result == v) {
    for (final c in dyn.calls) {
      c['await'] = true;
    }
  }
  f.suspend();
  return v;
}

// --- assignment -----------------------------------------------------------

int _assignment(FnLower f, AssignmentExpression e) {
  final op = e.operator.type;
  int value;
  if (op == TokenType.EQ) {
    value = lowerExpr(f, e.rightHandSide);
  } else if (op == TokenType.QUESTION_QUESTION_EQ) {
    // `x ??= v`: v is evaluated and assigned only when x is null; the value is x either way
    final cur = lowerExpr(f, e.leftHandSide);
    // the analyzer says the type of what is read here on the assignment (readType), not on the left side: without it the
    // value is not a pointer, and the object that it is would be another one than the one that the variable holds
    final read = e.readType;
    if (read != null && f.out.locals[cur].type.isEmpty) {
      f.out.locals[cur] = Local(f.out.locals[cur].name, typeId(read), typeClass(read));
    }
    final result = f.tmp(e.staticType);
    f.emit('copy', dsts: [result], args: [cur], at: f.pos(e));
    final nilc = f.nilConst(f.pos(e));
    final isNull = f.local('', null);
    f.out.locals[isNull] = Local('', 'dart:core#bool', 'bool');
    f.emit('binop', dsts: [isNull], args: [cur, nilc], at: f.pos(e), more: {'operator': '=='});
    final assign = f.newBlock();
    final join = f.newBlock();
    f.branch(isNull, assign, join, f.pos(e));
    f.cur = assign;
    final v = lowerExpr(f, e.rightHandSide);
    f.emit('copy', dsts: [result], args: [v], at: f.pos(e));
    lowerAssign(f, e.leftHandSide, v);
    f.jump(join);
    f.cur = join;
    return result;
  } else {
    final cur = lowerExpr(f, e.leftHandSide);
    final r = lowerExpr(f, e.rightHandSide);
    // an operator that the code defines is a call of its body (`a += b` calls `+`)
    final m = e.element;
    if (m != null && _hasBodyHere(f, m)) {
      value = _call(f, m, cur, [r], e.staticType, e, f.pos(e));
    } else {
      final d = f.tmp(e.staticType);
      final lex = e.operator.lexeme;
      f.emit('binop', dsts: [d], args: [cur, r], at: f.pos(e), more: {'operator': lex.substring(0, lex.length - 1)});
      value = d;
    }
  }
  lowerAssign(f, e.leftHandSide, value);
  return value;
}

/// The element that `x++`, `--x` and `x += 1` read: the operand has none of its own.
Element? _readElementOf(Expression x) {
  final p = x.parent;
  if (p is AssignmentExpression && identical(p.leftHandSide, x)) return p.readElement;
  if (p is PostfixExpression && identical(p.operand, x)) return p.readElement;
  if (p is PrefixExpression && identical(p.operand, x)) return p.readElement;
  return null;
}

/// The element that an assignment, or `x++` / `--x`, writes: it is the one the
/// operation says (the operand of `++` has none of its own).
Element? _writeElementOf(Expression x) {
  final p = x.parent;
  if (p is AssignmentExpression && identical(p.leftHandSide, x)) return p.writeElement;
  if (p is PostfixExpression && identical(p.operand, x)) return p.writeElement;
  if (p is PrefixExpression && identical(p.operand, x)) return p.writeElement;
  return null;
}

void lowerAssign(FnLower f, Expression target, int value) {
  var x = target;
  while (x is ParenthesizedExpression) {
    x = x.expression;
  }
  final at = f.pos(x);
  switch (x) {
    case SimpleIdentifier():
      final el = x.element;
      final we = _writeElementOf(x) ?? el;
      if (we == null) {
        f.emit('unsupported', at: at, more: {'reason': 'assignment to a name that does not resolve: ${x.name}'});
        return;
      }
      if (_isLocal(we)) {
        f.writeVar(we.baseElement, x.staticType, value, at);
      } else {
        _writeMember(f, we, null, x, value, at);
      }
    case PrefixedIdentifier():
      final pre = x.prefix.element;
      final we = _writeElementOf(x) ?? x.identifier.element;
      if (pre is PrefixElement || pre is InterfaceElement) {
        _writeMember(f, we, null, x, value, f.pos(x, x.identifier.offset));
      } else {
        final base = lowerExpr(f, x.prefix);
        _writeMember(f, we, base, x, value, f.pos(x, x.identifier.offset), dynamicName: x.identifier.name);
      }
    case PropertyAccess():
      final we = _writeElementOf(x) ?? x.propertyName.element;
      final t = x.target;
      final base = t == null ? f.cascade : lowerExpr(f, t);
      _writeMember(f, we, base, x, value, f.pos(x, x.propertyName.offset), dynamicName: x.propertyName.name);
    case IndexExpression():
      final t = x.target;
      final base = t == null ? f.cascade! : lowerExpr(f, t);
      final idx = lowerExpr(f, x.index);
      final w = _writeElementOf(x) ?? x.element;
      if (w is ExecutableElement && _hasBodyHere(f, w)) {
        _call(f, w, base, [idx, value], null, x, at);
        return;
      }
      final isMap = _isMap(x.target?.staticType);
      f.emit('index_store', args: [base, idx, value], at: at, more: {if (isMap) 'keyed': true, ..._elemMore(_fixedElem(x.target?.staticType, x.index))});
    default:
      f.emit('unsupported', at: at, more: {'reason': 'assignment to ${x.runtimeType}'});
  }
}

bool _isMap(DartType? t) => t is InterfaceType && t.element.name == 'Map';

void _writeMember(FnLower f, Element? el, int? base, AstNode n, int value, Pos at, {String? dynamicName}) {
  if (el == null) {
    // a member of a dynamic value
    if (base != null && dynamicName != null) {
      _dynamicWrite(f, base, dynamicName, n, value, at);
    } else {
      f.emit('unsupported', at: at, more: {'reason': 'assignment to a name that does not resolve: ${dynamicName ?? n.toSource()}'});
    }
    return;
  }
  var target = el.baseElement;
  if (target is PropertyAccessorElement && target.isOriginVariable) target = target.variable.baseElement;
  switch (target) {
    case FieldElement():
      if (target.isStatic) {
        _globalStore(f, target, value, at);
        return;
      }
      final st = target.setter;
      if (st != null && f.prog.overriddenAccessors.contains(funcId(st))) {
        _call(f, st, base, [value], null, n, at);
        return;
      }
      final b = base ?? f.readVar(thisKey, null, at);
      f.emit('field_store', args: [b, value], at: f.unit.fieldPos(n, at.offset), more: {'field': target.name ?? '', ...erasedStore(target.type)});
    case TopLevelVariableElement():
      _globalStore(f, target, value, at);
    case PropertyAccessorElement():
      // an explicit setter: a call
      _call(f, target, base, [value], null, n, at);
    default:
      f.emit('unsupported', at: at, more: {'reason': 'assignment to ${target.runtimeType}'});
  }
}

// --- indexing and collections ---------------------------------------------

int _index(FnLower f, IndexExpression e) {
  final t = e.target;
  final base = t == null ? f.cascade! : lowerExpr(f, t);
  final idx = lowerExpr(f, e.index);
  // an index operator that the code defines is a call of its body (`a[i] += v` reads with `[]`: the element of the
  // index expression itself is the `[]=` that writes)
  final re = _readElementOf(e);
  final m = re is ExecutableElement ? re : e.element;
  if (m != null && _hasBodyHere(f, m)) return _call(f, m, base, [idx], e.staticType, e, f.pos(e));
  final d = f.tmp(e.staticType);
  final isMap = _isMap(t?.staticType);
  f.emit('index_load', dsts: [d], args: [base, idx], at: f.pos(e), more: {if (isMap) 'keyed': true, ..._elemMore(_readElem(t, e.index))});
  return d;
}

int _collection(FnLower f, TypedLiteral e, NodeList<CollectionElement> elements, {required bool isMap}) {
  final d = f.tmp(e.staticType);
  f.emit('alloc', dsts: [d], at: f.pos(e), more: {'type': typeId(e.staticType), 'class': 'container'});
  var n = 0;
  // Only a list literal whose elements are all plain expressions and are not more than maxFixedElem has known places.
  final positional = e is ListLiteral && elements.length <= maxFixedElem && elements.every((x) => x is Expression);
  // a list literal with an `if`, a `?x` or a `for` that stays here, or a spread of a local list literal, has a place per element (`plan`, elemidx.dart); a Set literal is `setCells` below
  final plan = _litCells(e, elements);
  final cells = plan?.cells;
  final setCells = !isMap && e is SetOrMapLiteral && _setCells(e, elements);
  // a map literal with a constant integer key per entry that stays here has a cell per key (elemidx.dart)
  final mapCells = isMap && _mapCells(e);
  Map<String, Object?> elemAt(int k) => (positional || setCells) && k < maxFixedElem ? {'index': k + 1} : const {};
  void add(CollectionElement el) {
    switch (el) {
      case MapLiteralEntry():
        final k = lowerExpr(f, el.key);
        final v = lowerExpr(f, el.value);
        f.emit('index_store', args: [d, k, v], at: f.pos(el), more: {'keyed': true, if (mapCells) ..._elemMore(_constKey(el.key))});
      case Expression():
        final v = lowerExpr(f, el);
        final i = f.constant('int', '$n', null, f.pos(el));
        f.emit('index_store', args: [d, i, v], at: f.pos(el), more: isMap ? {'keyed': true} : cells != null ? _elemMore(cells[el] ?? 0) : elemAt(n));
        n++;
      case SpreadElement() when plan?.spreads[el] != null:
        // a list literal of known length: its element k is the element at the place of the spread + k
        final (from, src) = plan!.spreads[el]!;
        final sv = lowerExpr(f, el.expression);
        for (var k = 0; k < src.elements.length; k++) {
          final x = f.tmp(null);
          f.emit('index_load', dsts: [x], args: [sv, f.constant('int', '$k', null, f.pos(el))], at: f.pos(el), more: _elemMore(k + 1));
          f.emit('index_store', args: [d, f.constant('int', '${n++}', null, f.pos(el)), x], at: f.pos(el), more: _elemMore(from + k + 1));
        }
      case SpreadElement():
        final v = lowerExpr(f, el.expression);
        // a map's spread (`{...o}`) puts the keys of o as the keys and the values of o as the values, as `o.keys` and `o.values` read them
        // (the models of Map.keys and Map.values), so that `keys` and `values` of the result do not see the other one
        // A `keys` or `values` that a class of the program overrides (a `MapBase` subclass) is followed as it is for a call written
        // as `o.keys`: the getter of the static type of the spread is the callee, with the overrides as its candidates (`_spreadGetter`).
        // With no such getter the call has no candidates: only the model reads the map.
        if (isMap) {
          int part(String name) {
            final g = _spreadGetter(f, el.expression.staticType, name);
            if (g != null) return _call(f, g.$1, v, const [], g.$1.returnType, el, f.pos(el), isGetter: true, recvClass: g.$2);
            final dst = f.tmp(null);
            f.emit('call', dsts: [dst], args: [v], at: f.pos(el), more: {
              'callee': {'kind': 'dynamic', 'symbol': 'dart:core#Map.$name', 'candidates': <String>[]},
              // the values that are objects are read out field by field, as an element of a list is (elemsout.dart)
              if (name == 'values' && _holdsObjects(_Out.element, _mapValue(el.expression.staticType)) && _copiesEntries(f, el.expression.staticType) && _copiesEntries(f, e.staticType)) 'elems': _Out.element.name
            });
            return dst;
          }
          final ks = part('keys');
          final vs = part('values');
          f.emit('index_store', args: [d, ks, vs], at: f.pos(el), more: {'keyed': true});
        } else {
          // The elements of s are put in the new collection one by one, as `[for (final x in s) x]` does: a store of s itself
          // as one element would put what each element holds one level below where it is read. The copy to a value of the
          // element type is what a `for` element does when it declares its variable: without it the element of an iterable of
          // the code, or of `Map.values`, is not read back from the new collection. A map's spread is above: the model of
          // Map.values gives the value itself, so a copy of its elements would be one level too deep.
          f.forEachLoop({}, v, () {}, false, (w) {
            final x = f.tmp(FnLower._iterableElement(el.expression.staticType));
            f.emit('copy', dsts: [x], args: [w], at: f.pos(el));
            f.emit('index_store', args: [d, f.constant('int', '${n++}', null, f.pos(el)), x], at: f.pos(el));
          }, at: f.pos(el), over: el.expression);
        }
      case IfElement():
        final cc = el.caseClause;
        if (cc != null) {
          // `if (value case pattern when guard) a else b`: the pattern binds in the then branch, as in an `if` statement
          final thenB = f.newBlock();
          final elseB = f.newBlock();
          final join = f.newBlock();
          final v = lowerExpr(f, el.expression);
          f.bindGuarded(cc.guardedPattern, v, elseB);
          f.jump(thenB);
          f.cur = thenB;
          add(el.thenElement);
          f.jump(join);
          f.cur = elseB;
          final other = el.elseElement;
          if (other != null) add(other);
          f.jump(join);
          f.cur = f._reached(join) ? join : null;
          break;
        }
        // Both branches may contribute: lower them in sequence, after the test.
        lowerExpr(f, el.expression);
        add(el.thenElement);
        final other = el.elseElement;
        if (other != null) add(other);
      case ForElement():
        _forElement(f, el, add);
      case NullAwareElement():
        // `?x`: the element is there when x is not null; x is what it holds
        final v = lowerExpr(f, el.value);
        final i = f.constant('int', '${n++}', null, f.pos(el));
        f.emit('index_store', args: [d, i, v], at: f.pos(el), more: isMap ? {'keyed': true} : _elemMore(cells?[el] ?? 0));
      default:
        f.emit('unsupported', at: f.pos(el), more: {'reason': 'collection element ${el.runtimeType}'});
    }
  }

  for (final el in elements) {
    add(el);
  }
  return d;
}

int _cascade(FnLower f, CascadeExpression e) {
  final base = lowerExpr(f, e.target);
  final saved = f.cascade;
  f.cascade = base;
  for (final s in e.cascadeSections) {
    lowerExpr(f, s);
  }
  f.cascade = saved;
  return base;
}

// --- closures -------------------------------------------------------------

/// A function inside the function [f] for the code [node], lowered by [body]: it takes what it uses of [f] as it is lowered.
(String, FnLower) _nested(FnLower f, AstNode node, void Function(FnLower child, Pos at) body) {
  final id = '${f.out.id}\$${f.nextClosure()}';
  final out = FuncOut(id)
    ..symbol = ''
    ..dep = f.out.dep; // a closure of a dependency is a function of the dependency
  out.pos = f.pos(node);
  out.end = f.unit.at(node.end);
  final child = FnLower(f.prog, f.unit, out, parent: f, cells: f.cells, assigned: f.assigned);
  body(child, out.pos);
  f.unit.funcTexts(id, node);
  f.prog.out.func(out);
  return (id, child);
}

/// The closure of [id] as a value, holding what [captures] are where this is emitted.
int _makeClosure(FnLower f, String id, List<Object> captures, DartType? t, Pos at) {
  final d = f.tmp(t);
  final args = <int>[];
  for (final key in captures) {
    final l = f._lookup(key, null, wantCell: false);
    if (l != null) args.add(l);
  }
  f.emit('make_closure', dsts: [d], args: args, at: at, more: {'func': id});
  return d;
}

int lowerClosure(FnLower f, FunctionExpression fe, {String? name, Object? selfKey}) {
  final params = <(Object, String, DartType?)>[];
  final fel = fe.declaredFragment?.element;
  for (final p in fel == null ? const <FormalParameterElement>[] : orderedParams(fel)) {
    params.add((p, p.name ?? '', p.type));
  }
  final (id, child) = _nested(f, fe, (child, at) {
    if (selfKey != null) {
      child.selfKey = selfKey;
      child.selfFunc = child.out.id;
    }
    child.lowerBody(params: params, body: fe.body, at: at);
  });
  final d = _makeClosure(f, id, child.captures, fe.staticType, f.pos(fe));
  f.prog.funcTypes.func(id, fe.staticType, f.unit.unit.declaredFragment?.element);
  return d;
}

/// `[for (final x in xs) element]`: the element is made once per step of the
/// loop, with the variable bound.
void _forElement(FnLower f, ForElement el, void Function(CollectionElement) add) {
  final parts = el.forLoopParts;
  final isAwait = el.awaitKeyword != null;
  switch (parts) {
    case ForEachPartsWithDeclaration():
      final it = lowerExpr(f, parts.iterable);
      final v = parts.loopVariable.declaredFragment?.element;
      f.forEachLoop({}, it, () => add(el.body), isAwait, (value) {
        if (v != null) f.declare(v.baseElement, parts.loopVariable.name.lexeme, v.type, value, f.pos(parts.loopVariable));
      }, at: f.pos(el), over: parts.iterable, declared: v?.type);
    case ForEachPartsWithIdentifier():
      final it = lowerExpr(f, parts.iterable);
      f.forEachLoop({}, it, () => add(el.body), isAwait, (value) => f.assign(parts.identifier, value), at: f.pos(el), over: parts.iterable, declared: FnLower._assignedType(parts.identifier));
    case ForEachPartsWithPattern():
      final it = lowerExpr(f, parts.iterable);
      f.forEachLoop({}, it, () => add(el.body), isAwait, (value) => f.bindLoopPattern(parts.pattern, value), at: f.pos(el), over: parts.iterable);
    case ForPartsWithDeclarations():
      for (final v in parts.variables.variables) {
        final init = v.initializer;
        final value = init == null ? null : lowerExpr(f, init);
        final e = v.declaredFragment?.element;
        if (e != null) f.declare(e.baseElement, v.name.lexeme, e.type, value, f.pos(v));
      }
      f.classicFor({}, parts.condition, parts.updaters, () => add(el.body));
    case ForPartsWithExpression():
      final i = parts.initialization;
      if (i != null) lowerExpr(f, i);
      f.classicFor({}, parts.condition, parts.updaters, () => add(el.body));
    case ForPartsWithPattern():
      f.bindForPattern(parts.variables);
      f.classicFor({}, parts.condition, parts.updaters, () => add(el.body));
  }
}
