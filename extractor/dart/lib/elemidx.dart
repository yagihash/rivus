part of 'lower.dart';

// Elements of a list that an index names by a constant have a cell of their own in the analysis (`ir.Instr.Index` of an
// index_load and an index_store, internal/taint/elemidx.go): k+1 for the element k when k is a small constant, 0 for any
// element. The same rule as Go's (internal/frontend/goir/elem.go). A map or a set has no position, and an element that a
// spread puts into a literal is not at a place that is known, so none of them gets an index.
//
// An `if`, an `if case`, a `?x` or a `for` element moves the places of what comes after it, so a literal that has one gets
// places only in the shapes below (_litCells), and only when the list stays in the function that makes it (_staysHere: no other
// code can read it at a place that the cells would not tell). Any other literal is one cell, as it was.

/// The elements below this have a cell of their own; a literal longer than this is one cell, as it was.
const maxFixedElem = 8;

bool _isList(DartType? t) {
  if (t is! InterfaceType) return false;
  return t.element.name == 'List' || t.allSupertypes.any((s) => s.element.name == 'List');
}

/// k+1 for `target[idx]` when target is a list and idx is an integer literal below [maxFixedElem]; 0 otherwise.
int _fixedElem(DartType? target, Expression idx) {
  var e = idx;
  while (e is ParenthesizedExpression) {
    e = e.expression;
  }
  if (e is! IntegerLiteral || !_isList(target)) return 0;
  final k = e.value;
  if (k == null || k < 0 || k >= maxFixedElem) return 0;
  return k + 1;
}

/// The `index` entry of an index_load or an index_store for the element k (k+1), or nothing when it is any element.
Map<String, Object?> _elemMore(int k1) => k1 > 0 ? {'index': k1} : const {};

/// The place of the cell that the `for` element of the literal a local variable holds writes (_litCells), by the variable.
final _forCell = Expando<int>('forCell');

/// _fixedElem of a read `target[idx]`: a place at or after the `for` element of a literal that the variable holds is the cell of
/// that element (the loop puts any number of elements there, each from its one expression).
int _readElem(Expression? target, Expression idx) {
  final k1 = _fixedElem(target?.staticType, idx);
  if (k1 == 0 || target is! SimpleIdentifier) return k1;
  final v = target.element?.baseElement;
  final p = v == null ? null : _forCell[v];
  return p != null && k1 > p + 1 ? p + 1 : k1;
}

/// The cells (k+1) of the elements of a list literal that has an `if`, an `if case`, a `?x` or a `for` element, by the
/// expression that is stored (the element, the branch of an `if`, the body of a `for`); null when the elements are not told
/// apart (each is any element, as before). The places are known in this shape:
///
///   - plain expressions, each at its place, then at most one element that is the last of the literal:
///   - an `if` or an `if case` whose branches are plain expressions, or a `?x`: what it puts is at the place after them (both
///     branches at the same place);
///   - a `for` whose body is a plain expression: every element it puts is in one cell, the place after them. A read of that
///     place or of a later one reads that cell (_readElem).
///
/// The list is the value of a local variable that is read only by an index (`l[k]`) and by `first` and `last` (_staysHere).
Map<AstNode, int>? _litCells(TypedLiteral e, NodeList<CollectionElement> elements) {
  if (e is! ListLiteral || elements.isEmpty || elements.length > maxFixedElem || elements.every((x) => x is Expression)) return null;
  final cells = Map<AstNode, int>.identity();
  int? forAt;
  for (var i = 0; i < elements.length; i++) {
    final el = elements[i];
    final last = i == elements.length - 1;
    switch (el) {
      case Expression():
        cells[el] = i + 1;
      case IfElement(thenElement: Expression t) when last && (el.elseElement == null || el.elseElement is Expression):
        cells[t] = i + 1;
        final o = el.elseElement;
        if (o != null) cells[o] = i + 1;
      case NullAwareElement() when last:
        cells[el] = i + 1;
      case ForElement(body: Expression b) when last:
        cells[b] = i + 1;
        forAt = i;
      default:
        // default-ok: another shape is not lowered here: its elements stay any element ([]), as before
        return null;
    }
  }
  final v = _staysHere(e);
  if (v == null) return null;
  if (forAt != null) _forCell[v] = forAt;
  return cells;
}

/// The local variable that the literal is the value of, when it holds that list for good and nothing but this function reads
/// it, and only at places: `final l = [...]` (or `var l`) that is never assigned, and whose every use is a read `l[k]`, `l.first`
/// or `l.last` in the same function (not in a closure). Any other use (a call that is given it, a return, a capture, a write
/// `l[k] = v`, a method of the list) could read or move an element at a place that the cells do not tell: null then.
Element? _staysHere(ListLiteral e) {
  final decl = e.parent;
  if (decl is! VariableDeclaration || !identical(decl.initializer, e) || decl.parent?.parent is! VariableDeclarationStatement) return null;
  final v = decl.declaredFragment?.element.baseElement;
  final body = e.thisOrAncestorOfType<FunctionBody>();
  if (v == null || body == null) return null;
  final uses = _ListUses(v, body);
  body.accept(uses);
  return uses.ok ? v : null;
}

class _ListUses extends RecursiveAstVisitor<void> {
  _ListUses(this.v, this.body);

  final Element v;
  final FunctionBody body;
  bool ok = true;

  @override
  void visitSimpleIdentifier(SimpleIdentifier node) {
    if (!identical(node.element?.baseElement, v)) return;
    if (!identical(node.thisOrAncestorOfType<FunctionBody>(), body) || !_placeRead(node)) ok = false;
  }

  static bool _placeRead(SimpleIdentifier node) {
    final p = node.parent;
    bool firstLast(SimpleIdentifier name) => (name.name == 'first' || name.name == 'last') && !name.inSetterContext();
    return switch (p) {
      IndexExpression() => identical(p.target, node) && !p.inSetterContext(),
      PrefixedIdentifier() => identical(p.prefix, node) && firstLast(p.identifier),
      PropertyAccess() => identical(p.target, node) && firstLast(p.propertyName),
      _ => false,
    };
  }
}
