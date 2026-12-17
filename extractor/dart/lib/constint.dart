part of 'lower.dart';

// The value of an index or a key that the code fixes before it runs: what `_fixedElem` and `_constKey` (elemidx.dart) need to give an
// element a cell of its own. Go gets the same from go/ssa's constants and from a local variable that is only ever given one constant
// (internal/frontend/goir/mapelem.go). An expression that is not folded here (any other call, field, parameter, a variable that is
// assigned again) is not a constant: its element is any element, as before, and the note stays.

/// Intermediate values at or beyond this are not followed: the VM's 64-bit integers and the web's would no longer agree.
///
/// `~` and the bit operations `& | ^ << >>` are folded only where the VM and the web agree. The web computes them on 32 bits, so a negative
/// operand or result (`~1` is -2 on the VM) or one past 2^31 is another number there, and it would put the element in another cell. `~` is
/// folded when its result is in [0, 2^31) (`~(-2)` is 1), the others (see _bitFold) when both operands and the result are.
const _foldLimit = 1 << 31;

/// How many times _constInt stopped at the depth limit. A null that comes from the limit is not a decision about the expression: it
/// depends on where the expression was reached from (see _localConstInt).
int _depthCuts = 0;

/// A `const` variable is folded to the value `computeConstantValue` gives, which is the VM's: the analyzer does not hand over its
/// initializer as an AST that _constInt can read, so the rule above (nothing at or beyond 2^31, the bit operations only in range) is
/// applied to the variable's final value and not to what its initializer passes through. A const whose initializer goes past 2^31 on the
/// way and comes back (`(1 << 40) >> 38` is 4 on the VM and 0 on the web) may therefore be folded to a cell that the web does not agree
/// with. No row of the bench has such a const; fold the initializer here when one turns up.
///
/// The int value of [e] when it is an integer literal, a `const` variable of int, a local variable that is given one such value
/// where it is declared and is never assigned again, or `-`, `~`, `+ - * ~/ % & | ^ << >>` of such values; null otherwise.
int? _constInt(Expression e, [int depth = 0]) {
  if (depth > 8) {
    _depthCuts++;
    return null;
  }
  final v = _constIntRaw(e, depth);
  return v != null && v.abs() < _foldLimit ? v : null;
}

bool _webSafe(int v) => v >= 0 && v < _foldLimit;

/// `a op b` for `& | ^ << >>`, or null when the operands or the result are outside [0, 2^31) or the shift count is outside 0..31.
int? _bitFold(String op, int a, int b) {
  if (!_webSafe(a) || !_webSafe(b)) return null;
  final r = switch (op) {
    '&' => a & b,
    '|' => a | b,
    '^' => a ^ b,
    '<<' => b > 31 ? null : a << b,
    '>>' => b > 31 ? null : a >> b,
    _ => null,
  };
  return r != null && _webSafe(r) ? r : null;
}

int? _constIntRaw(Expression e, int depth) {
  switch (e) {
    case ParenthesizedExpression():
      return _constInt(e.expression, depth + 1);
    case IntegerLiteral():
      return (e.staticType?.isDartCoreInt ?? false) ? e.value : null;
    case SimpleIdentifier():
      if (e.inSetterContext() || !(e.staticType?.isDartCoreInt ?? false)) return null;
      var v = e.element?.baseElement;
      // a top-level or static `const` is read through its getter
      if (v is PropertyAccessorElement) v = v.variable;
      if (v is! VariableElement) return null;
      if (v.isConst) return v.computeConstantValue()?.toIntValue();
      return _localConstInt(v, e, depth);
    case PrefixExpression():
      final x = _constInt(e.operand, depth + 1);
      if (x == null) return null;
      return switch (e.operator.lexeme) { '-' => -x, '~' => x < 0 ? ~x : null, _ => null };
    case BinaryExpression():
      if (!(e.staticType?.isDartCoreInt ?? false)) return null;
      final a = _constInt(e.leftOperand, depth + 1);
      final b = _constInt(e.rightOperand, depth + 1);
      if (a == null || b == null) return null;
      return switch (e.operator.lexeme) {
        '+' => a + b,
        '-' => a - b,
        '*' => a * b,
        '~/' => b == 0 ? null : a ~/ b,
        '%' => b == 0 ? null : a % b,
        '&' || '|' || '^' || '<<' || '>>' => _bitFold(e.operator.lexeme, a, b),
        _ => null,
      };
    default:
      // default-ok: any other expression is not folded: its element is any element, as before
      return null;
  }
}

/// The memo of _localConstInt, by the local variable: its folded value, or null when it is not fixed (the initializer is not folded, or
/// something in the function, a closure included, writes it). It holds null while the variable is being decided. A null that the depth
/// limit caused is not kept: the variable may be folded from a shallower place, whatever the order of the calls.
final _localConst = Expando<_LocalConst>('localConst');

class _LocalConst {
  _LocalConst(this.value);
  final int? value;
}

int? _localConstInt(VariableElement v, Expression use, int depth) {
  final memo = _localConst[v];
  if (memo != null) return memo.value;
  // a variable that is being decided meets itself only through its own initializer (`var a = a`: an error); stop there
  _localConst[v] = _LocalConst(null);
  FunctionBody? body;
  for (AstNode? n = use; n != null; n = n.parent) {
    if (n is FunctionBody) body = n;
  }
  final cuts = _depthCuts;
  int? value;
  if (body != null) {
    final finder = _DeclFinder(v);
    body.accept(finder);
    final init = finder.init;
    if (init != null) {
      final w = _Writes(v);
      body.accept(w);
      if (!w.written) value = _constInt(init, depth + 1);
    }
  }
  if (value == null && _depthCuts != cuts) {
    _localConst[v] = null;
    return null;
  }
  _localConst[v] = _LocalConst(value);
  return value;
}

class _Writes extends RecursiveAstVisitor<void> {
  _Writes(this.v);
  final Element v;
  bool written = false;

  @override
  void visitSimpleIdentifier(SimpleIdentifier node) {
    if (identical(node.element?.baseElement, v) && node.inSetterContext()) written = true;
  }

  // the two places that write a variable without an assignment expression: `(a, b) = r` and `for (a in xs)`
  @override
  void visitAssignedVariablePattern(AssignedVariablePattern node) {
    if (identical(node.element?.baseElement, v)) written = true;
    super.visitAssignedVariablePattern(node);
  }

  @override
  void visitForEachPartsWithIdentifier(ForEachPartsWithIdentifier node) {
    if (identical(node.identifier.element?.baseElement, v)) written = true;
    super.visitForEachPartsWithIdentifier(node);
  }
}
