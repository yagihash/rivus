part of 'lower.dart';

// Patterns (Dart 3): a pattern is tests on a value, reads of its parts, and
// the variables it binds. A test that fails goes to [fail]; the code after
// the pattern is the code where it matched. Exhaustiveness is not reasoned
// about (but for the last case of an exhaustive switch): the edge for "nothing
// matched" stays.

extension PatternLowering on FnLower {
  void _bindVar(Object key, String name, DartType? t, int value, Pos at) {
    if (vars.containsKey(key) || cellVars.containsKey(key)) {
      writeVar(key, t, value, at);
    } else {
      declare(key, name, t, value, at);
    }
  }

  /// Branches on a test: on to the code that follows when it holds, to
  /// [fail] when it does not.
  void _test(int cond, Blk fail, Pos at) {
    if (cur == null) return;
    final ok = newBlock();
    branch(cond, ok, fail, at);
    cur = ok;
  }

  /// The negation of [_test]: to [fail] when the condition holds, on to the
  /// code that follows when it does not.
  void _testNot(int cond, Blk fail, Pos at) {
    if (cur == null) return;
    final ok = newBlock();
    branch(cond, fail, ok, at);
    cur = ok;
  }

  int _boolLocal() {
    final d = local('', null);
    out.locals[d] = Local('', 'dart:core#bool', 'bool');
    return d;
  }

  int _isType(int v, String type, Pos at) {
    final tn = constant('string', type, null, at);
    final d = _boolLocal();
    emit('binop', dsts: [d], args: [v, tn], at: at, more: {'operator': 'is'});
    return d;
  }

  void bindPattern(DartPattern p, int v, Blk fail) {
    if (cur == null) return;
    final at = pos(p);
    // a test that no case below writes: the type of a variable or a wildcard, and the shape of a list, a map or a record
    if (_canMiss(p)) {
      final tested = switch (p) {
        DeclaredVariablePattern(:final type) || WildcardPattern(:final type) => type?.type,
        ListPattern() => p.requiredType,
        _ => p.matchedValueType,
      };
      _test(_isType(v, typeId(tested), at), fail, at);
    }
    switch (p) {
      case ParenthesizedPattern():
        bindPattern(p.pattern, v, fail);
      case DeclaredVariablePattern():
        final el = p.declaredFragment?.element;
        if (el == null) {
          emit('unsupported', at: at, more: {'reason': 'a variable of a pattern that does not resolve: ${p.name.lexeme}'});
          return;
        }
        _bindVar(el.baseElement, p.name.lexeme, el.type, v, at);
      case AssignedVariablePattern():
        final el = p.element;
        if (el != null && _isLocal(el)) {
          writeVar(el.baseElement, null, v, at);
        } else {
          emit('unsupported', at: at, more: {'reason': 'a pattern that assigns to ${el == null ? 'a name that does not resolve' : 'a variable that is not local'}: ${p.toSource()}'});
        }
      case WildcardPattern():
        break;
      case ConstantPattern():
        final c = expr(p.expression);
        // `c == v`: a `==` that some code defines is a call (a constant of `int` or `String` is not)
        final t = p.expression.staticType;
        final m = lookUpMethod(t, '==');
        final cls = t is InterfaceType ? t.element : null;
        if (m != null && cls != null && cls.library.uri.scheme != 'dart' && (_hasBodyHere(this, m) || prog.candidates(m, cls).isNotEmpty)) {
          final r = _call(this, m, c, [v], null, p, at, recvClass: cls);
          _test(r, fail, at);
          break;
        }
        final eq = _boolLocal();
        emit('binop', dsts: [eq], args: [v, c], at: at, more: {'operator': '=='});
        _test(eq, fail, at);
      case RelationalPattern():
        final c = expr(p.operand);
        // `v < c`: an operator that some code defines is a call of its body, and so is an operator of the SDK that some code
        // overrides (`case == c` on an `Object` reaches `P.==`; `case != null` calls no `==`)
        final m = p.element;
        if (m != null && !(p.operand is NullLiteral && (p.operator.lexeme == '==' || p.operator.lexeme == '!=')) && (_hasBodyHere(this, m) || _overriddenHere(this, m, p))) {
          final r = _call(this, m, v, [c], null, p, at);
          if (p.operator.lexeme == '!=') {
            // `v != c` is `!(v == c)` and `p.element` of it is the `==`: call it, and the pattern fails when it holds
            _testNot(r, fail, at);
          } else {
            _test(r, fail, at);
          }
          break;
        }
        final r = _boolLocal();
        emit('binop', dsts: [r], args: [v, c], at: at, more: {'operator': p.operator.lexeme});
        _test(r, fail, at);
      case CastPattern():
        final d = tmp(p.type.type);
        emit('type_assert', dsts: [d], args: [v], at: at, more: {'type': typeId(p.type.type)});
        bindPattern(p.pattern, d, fail);
      case NullCheckPattern():
        // `p?` matches only a value that is not null: the edge for null goes to [fail]
        final ne = _boolLocal();
        emit('binop', dsts: [ne], args: [v, nilConst(at)], at: at, more: {'operator': '!='});
        _test(ne, fail, at);
        bindPattern(p.pattern, v, fail);
      case NullAssertPattern():
        // `p!` throws on null (it does not fail to match): the edge for null goes to a block that throws, as `p?` goes to [fail]
        final ne = _boolLocal();
        emit('binop', dsts: [ne], args: [v, nilConst(at)], at: at, more: {'operator': '!='});
        final isNull = newBlock();
        final ok = newBlock();
        branch(ne, ok, isNull, at);
        cur = isNull;
        thr(constant('string', 'null check failed', null, at), at);
        cur = ok;
        bindPattern(p.pattern, v, fail);
      case LogicalAndPattern():
        bindPattern(p.leftOperand, v, fail);
        bindPattern(p.rightOperand, v, fail);
      case LogicalOrPattern():
        // Either side may match; both bind the same variables.
        final right = newBlock();
        final join = newBlock();
        bindPattern(p.leftOperand, v, right);
        jump(join);
        cur = right;
        bindPattern(p.rightOperand, v, fail);
        jump(join);
        cur = join;
      case ObjectPattern():
        final t = p.type.type;
        if (t != null) _test(_isType(v, typeId(t), at), fail, at);
        for (final f in p.fields) {
          final part = _patternField(f, v);
          bindPattern(f.pattern, part, fail);
        }
      case RecordPattern():
        final names = _recordFieldNames(p);
        for (final (i, f) in p.fields.indexed) {
          final name = names[i];
          // typed by what the pattern matches: a value of `dynamic` is of class "other", which holds no object, and the
          // object that a record holds (`final (fs, n) = world()`) would lose what its fields hold
          final d = tmp(f.pattern.matchedValueType);
          emit('field_load', dsts: [d], args: [v], at: pos(f), more: {'field': name});
          bindPattern(f.pattern, d, fail);
        }
      case ListPattern():
        var i = 0;
        var afterRest = false; // the places after a rest are counted from the end: not known
        for (final e in p.elements) {
          if (e is RestPatternElement) {
            afterRest = true;
            // the rest is a list of the same elements, and what it holds from the places a pattern names is not at the same
            // places in it: a view that does not start at the first element (ir.Instr.View), where each element is any element
            final sub = e.pattern;
            if (sub != null) {
              final r = tmp(p.matchedValueType);
              final src = _matchedLiteral(p);
              final after = p.elements.length - i - 1; // the elements after the rest
              if (src != null && i + after <= src.elements.length) {
                // the length of the list is known: the element k of the rest is the element k + i of the list, in a new list
                emit('alloc', dsts: [r], at: pos(e), more: {'type': typeId(p.matchedValueType), 'class': 'container'});
                // typed by the element of the list that is matched (a value of `dynamic` is of class "other", which holds no object)
                final mt = p.matchedValueType;
                final elemType = mt is InterfaceType && mt.typeArguments.length == 1 ? mt.typeArguments.single : null;
                for (var k = 0; k < src.elements.length - i - after; k++) {
                  final x = tmp(elemType);
                  emit('index_load', dsts: [x], args: [v, constant('int', '${i + k}', null, at)], at: pos(e), more: {'index': i + k + 1});
                  emit('index_store', args: [r, constant('int', '$k', null, at), x], at: pos(e), more: {'index': k + 1});
                }
              } else {
                emit('copy', dsts: [r], args: [v], at: pos(e), more: {'view': true});
              }
              bindPattern(sub, r, fail);
            }
            continue;
          }
          final idx = constant('int', '${i++}', null, at);
          final d = tmp((e as DartPattern).matchedValueType);
          emit('index_load', dsts: [d], args: [v, idx], at: pos(e), more: !afterRest && i <= maxFixedElem ? {'index': i} : {});
          bindPattern(e, d, fail);
        }
      case MapPattern():
        // a map literal that stays here has a cell per constant key, and a map pattern that matches it reads that cell (elemidx.dart)
        final cv = _caseValue(p);
        final cells = cv != null && _mapOf(cv) != null;
        for (final e in p.elements) {
          if (e is MapPatternEntry) {
            final k = expr(e.key);
            final d = tmp(e.value.matchedValueType);
            emit('index_load', dsts: [d], args: [v, k], at: pos(e), more: {'keyed': true, if (cells) ..._elemMore(_constKey(e.key))});
            bindPattern(e.value, d, fail);
          } else if (e is RestPatternElement) {
            final sub = e.pattern;
            if (sub != null) bindPattern(sub, v, fail);
          }
        }
    }
  }

  /// The value of a field an object pattern reads: a getter or a field.
  int _patternField(PatternField f, int base) {
    final at = pos(f);
    final el = f.element;
    if (el != null) {
      return _readMember(this, el, base, f, null, at);
    }
    // the member is not resolved: the type of the value is what the pattern of the field matches
    final d = tmp(f.pattern.matchedValueType);
    emit('field_load', dsts: [d], args: [base], at: at, more: {'field': f.effectiveName ?? ''});
    return d;
  }

  /// A guarded pattern: matched, and the guard holds; otherwise [fail].
  void bindGuarded(GuardedPattern g, int v, Blk fail) {
    bindPattern(g.pattern, v, fail);
    final w = g.whenClause;
    if (w != null && cur != null) {
      final ok = newBlock();
      cond(w.expression, ok, fail);
      cur = ok;
    }
  }
}

/// Whether a value can fail to match [p] by a test of [p] itself (its parts have their own) where no other code writes the
/// test: a constant, a relation, `?` and an object pattern write theirs, and a cast and `!` throw.
bool _canMiss(DartPattern p) => _refutable(p) && !_alwaysMatches(p);

/// Whether every value that [p] is given matches what [p] tests itself, by the static types.
bool _alwaysMatches(DartPattern p) => switch (p) {
  DeclaredVariablePattern(:final type) || WildcardPattern(:final type) => type == null || _isSubtype(p, p.matchedValueType, type.type),
  // `[...]` takes a list of any length; any other list pattern asks for a length
  ListPattern() => p.elements.length == 1 && p.elements.single is RestPatternElement && _isSubtype(p, p.matchedValueType, p.requiredType),
  // a key may be absent
  MapPattern() => false,
  RecordPattern() => _sameShape(p, p.matchedValueType),
  _ => true,
};

/// Whether [p] stands where a value may fail to match it and the code goes on elsewhere. Not in a declaration or an assignment
/// (the language makes the value match, or throws), and not in the last case of an exhaustive switch, unless the failure leads
/// to the other side of an `||`.
bool _refutable(DartPattern p) {
  AstNode node = p;
  while (true) {
    final up = node.parent;
    if (up is LogicalOrPattern && up.leftOperand == node) return true;
    if (up is GuardedPattern) return !_takesAllThatIsLeft(up);
    if (up is! DartPattern && up is! PatternField && up is! MapPatternEntry && up is! RestPatternElement) return false;
    node = up!;
  }
}

/// Whether every value that reaches the case of [g] matches its pattern: the last case of a switch expression or of a switch on
/// a type whose switches the language requires to be exhaustive (a guarded case there runs never, and its guard has its own edge).
bool _takesAllThatIsLeft(GuardedPattern g) {
  final c = g.parent;
  final s = c?.parent;
  if (c is SwitchExpressionCase && s is SwitchExpression) return s.cases.last == c;
  if (c is SwitchPatternCase && s is SwitchStatement) {
    final t = s.expression.staticType;
    return s.members.last == c && t != null && (_typeSystem(g) as TypeSystemImpl).isAlwaysExhaustive(t);
  }
  return false;
}

TypeSystem _typeSystem(AstNode n) => n.thisOrAncestorOfType<CompilationUnit>()!.declaredFragment!.element.typeSystem;

/// Whether every value of [from] is a value of [to]; not when one of them is not known.
bool _isSubtype(AstNode at, DartType? from, DartType? to) =>
    from != null && to != null && from is! InvalidType && to is! InvalidType && _typeSystem(at).isSubtypeOf(from, to);

/// The names of the fields of a record pattern, as the fields of a record are named (positionalName).
List<String> _recordFieldNames(RecordPattern p) {
  var i = 0;
  return [for (final f in p.fields) f.name?.name?.lexeme ?? f.effectiveName ?? positionalName(++i)];
}

/// Whether a value of [t] is a record with exactly the fields of [p].
bool _sameShape(RecordPattern p, DartType? t) {
  // null is no record: a nullable type does not have the shape
  if (t is! RecordType || t.nullabilitySuffix != NullabilitySuffix.none) return false;
  final names = {
    for (var i = 1; i <= t.positionalFields.length; i++) positionalName(i),
    for (final f in t.namedFields) f.name,
  };
  return names.length == p.fields.length && names.containsAll(_recordFieldNames(p));
}
