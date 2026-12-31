part of 'lower.dart';

// What a `dynamic` receiver held before it became `dynamic`. `d.m(x)` of a `dynamic` is a call of every method named `m`
// (Program.dynamicCandidates), and `d.x` or `d.x = v` of every getter or setter named `x`; when the classes of the values
// that were put in `d` are known, only the members of those classes, of their supertypes and of their subtypes can be
// reached, and the rest is left out. Whatever is not known (a parameter, a field, a value that is `dynamic` itself, a
// write that the scan does not read) gives null, and the
// candidates stay what the name gives.

/// The classes that the receiver [target] of a call may be an instance of, or null when they are not known.
/// Two shapes tell: `(v as dynamic)`, whose operand has a static type, and a local variable that is `dynamic` and
/// whose every write in the function it is declared in (the initializer, the `=` and `??=` assignments) has a static type that is a class.
/// Any other write (a compound assignment, `++`, `--`, a pattern, a `for` variable) gives null.
Set<InterfaceElement>? dynamicReceiverClasses(Expression target) {
  var t = target;
  while (t is ParenthesizedExpression) {
    t = t.expression;
  }
  if (t is AsExpression) {
    if (t.type.type is! DynamicType) return null;
    return _classesOf([t.expression.staticType]);
  }
  if (t is! SimpleIdentifier) return null;
  final v = t.element;
  if (v is! LocalVariableElement || v.type is! DynamicType) return null;
  final decl = v.firstFragment.offset;
  FunctionBody? body;
  for (AstNode? n = t.parent; n != null; n = n.parent) {
    if (n is FunctionBody && n.offset <= decl && decl < n.end) {
      body = n;
      break;
    }
  }
  if (body == null) return null;
  final scan = _WriteScan(v);
  body.accept(scan);
  if (scan.unknown || !scan.declared) return null;
  return _classesOf(scan.types);
}

/// The classes of [types] (a `Null` is no class: `d = null` leaves the receiver to what the other writes say), or null when one of them is not a class
/// or when none is. An extension type is no class at run time: the value is of its representation type, so that is what counts
/// (whatever the extension type implements says nothing of the class of the value).
Set<InterfaceElement>? _classesOf(List<DartType?> types) {
  final out = <InterfaceElement>{};
  for (var t in types) {
    while (t is InterfaceType && t.element is ExtensionTypeElement) {
      t = (t.element as ExtensionTypeElement).representation.type;
    }
    if (t is! InterfaceType) return null;
    if (t.isDartCoreNull) continue;
    out.add(t.element);
  }
  return out.isEmpty ? null : out;
}

class _WriteScan extends RecursiveAstVisitor<void> {
  _WriteScan(this.v);
  final LocalVariableElement v;
  final types = <DartType?>[];
  var declared = false;
  var unknown = false;

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    if (node.declaredFragment?.element == v) {
      declared = true;
      final init = node.initializer;
      if (init != null) types.add(init.staticType);
    }
    super.visitVariableDeclaration(node);
  }

  @override
  void visitAssignmentExpression(AssignmentExpression node) {
    if (node.writeElement == v) {
      final op = node.operator.type;
      if (op == TokenType.EQ || op == TokenType.QUESTION_QUESTION_EQ) {
        types.add(node.rightHandSide.staticType);
      } else {
        unknown = true;
      }
    }
    super.visitAssignmentExpression(node);
  }

  // `d++` and `--d` write `d` with what an operator returns
  @override
  void visitPostfixExpression(PostfixExpression node) {
    if (node.writeElement == v) unknown = true;
    super.visitPostfixExpression(node);
  }

  @override
  void visitPrefixExpression(PrefixExpression node) {
    if (node.writeElement == v) unknown = true;
    super.visitPrefixExpression(node);
  }

  @override
  void visitAssignedVariablePattern(AssignedVariablePattern node) {
    if (node.element == v) unknown = true;
    super.visitAssignedVariablePattern(node);
  }

  @override
  void visitDeclaredIdentifier(DeclaredIdentifier node) {
    if (node.declaredFragment?.element == v) unknown = true;
    super.visitDeclaredIdentifier(node);
  }

  @override
  void visitDeclaredVariablePattern(DeclaredVariablePattern node) {
    if (node.declaredFragment?.element == v) unknown = true;
    super.visitDeclaredVariablePattern(node);
  }
}
