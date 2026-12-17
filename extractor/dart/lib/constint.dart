part of 'lower.dart';

// The value of an index or a key that the code fixes before it runs: what `_fixedElem` and `_constKey` (elemidx.dart) need to give an
// element a cell of its own. Go gets the same from go/ssa's constants and from a local variable that is only ever given one constant
// (internal/frontend/goir/mapelem.go). An expression that is not folded here (any other call, field, parameter, a variable that is
// assigned again) is not a constant: its element is any element, as before, and the note stays.

/// Intermediate values at or beyond this are not followed: the VM's 64-bit integers and the web's would no longer agree.
const _foldLimit = 1 << 31;

/// The int value of [e] when it is an integer literal, a `const` variable of int, a local variable that is given one such value
/// where it is declared and is never assigned again, or `-`, `~`, `+ - * ~/ % & | ^ << >>` of such values; null otherwise.
int? _constInt(Expression e, [int depth = 0]) {
  if (depth > 8) return null;
  final v = _constIntRaw(e, depth);
  return v != null && v.abs() < _foldLimit ? v : null;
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
      return switch (e.operator.lexeme) { '-' => -x, '~' => ~x, _ => null };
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
        '&' => a & b,
        '|' => a | b,
        '^' => a ^ b,
        '<<' => b < 0 || b > 31 ? null : a << b,
        '>>' => b < 0 || b > 63 ? null : a >> b,
        _ => null,
      };
    default:
      // default-ok: any other expression is not folded: its element is any element, as before
      return null;
  }
}

/// The memo of _localConstInt, by the local variable: its folded value, or null when it is not fixed (the initializer is not folded, or
/// something in the function, a closure included, writes it). It holds null while the variable is being decided.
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
