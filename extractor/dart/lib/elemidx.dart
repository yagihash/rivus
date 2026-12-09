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
  if (_isMap(target?.staticType)) return target == null || _mapOf(target) == null ? 0 : _constKey(idx);
  final k1 = _fixedElem(target?.staticType, idx);
  if (k1 == 0 || target is! SimpleIdentifier) return k1;
  final v = target.element?.baseElement;
  final p = v == null ? null : _forCell[v];
  return p != null && k1 > p + 1 ? p + 1 : k1;
}

/// What _litCells decides for a literal: the cell (k+1) of each stored expression, and the spreads whose elements are copied one by
/// one from a list literal of known length (the place the first one lands at, and the literal).
class _LitPlan {
  final cells = Map<AstNode, int>.identity();
  final spreads = Map<AstNode, (int, ListLiteral)>.identity();
}

/// The cells (k+1) of the elements of a list literal that has an `if`, an `if case`, a `?x`, a `for` or a spread element, by the
/// expression that is stored (the element, the branch of an `if`, the body of a `for`); null when the elements are not told
/// apart (each is any element, as before). The places are known in this shape:
///
///   - plain expressions, each at its place, and spreads `...a` / `...?a` of a local list literal of plain expressions that stays
///     here (_listOf): its element k is the element at the place of the spread + k;
///   - then at most one element that is the last of the literal:
///   - an `if` or an `if case` whose branches are plain expressions, or a `?x`: what it puts is at the place after them (both
///     branches at the same place);
///   - a `for` whose body is a plain expression: every element it puts is in one cell, the place after them. A read of that
///     place or of a later one reads that cell (_readElem).
///
/// The list is the value of a local variable that is read only by an index (`l[k]`) and by `first` and `last` (_staysHere).
_LitPlan? _litCells(TypedLiteral e, NodeList<CollectionElement> elements) {
  if (e is! ListLiteral || elements.isEmpty || elements.length > maxFixedElem || elements.every((x) => x is Expression)) return null;
  final plan = _LitPlan();
  int? forAt;
  var at = 0; // the place of the next element
  for (var i = 0; i < elements.length; i++) {
    final el = elements[i];
    final last = i == elements.length - 1;
    switch (el) {
      case Expression():
        plan.cells[el] = ++at;
      case SpreadElement():
        final src = _listOf(el.expression);
        if (src == null || at + src.elements.length > maxFixedElem) return null;
        plan.spreads[el] = (at, src);
        at += src.elements.length;
      case IfElement(thenElement: Expression t) when last && (el.elseElement == null || el.elseElement is Expression):
        plan.cells[t] = at + 1;
        final o = el.elseElement;
        if (o != null) plan.cells[o] = at + 1;
        at++;
      case NullAwareElement() when last:
        plan.cells[el] = ++at;
      case ForElement(body: Expression b) when last:
        plan.cells[b] = at + 1;
        forAt = at++;
      default:
        // default-ok: another shape is not lowered here: its elements stay any element ([]), as before
        return null;
    }
    if (at > maxFixedElem) return null;
  }
  final v = _staysHere(e);
  if (v == null) return null;
  if (forAt != null) _forCell[v] = forAt;
  return plan;
}

/// The list literal of plain expressions (at most maxFixedElem) that a local variable `a` holds for good, when only this function
/// reads it and only at places or by a spread (so its length is the length of the literal); null otherwise.
ListLiteral? _listOf(Expression x) {
  while (x is ParenthesizedExpression) {
    x = x.expression;
  }
  if (x is! SimpleIdentifier) return null;
  final v = x.element?.baseElement;
  final body = x.thisOrAncestorOfType<FunctionBody>();
  if (v == null || body == null) return null;
  final finder = _DeclFinder(v);
  body.accept(finder);
  final init = finder.init;
  if (init is! ListLiteral || init.elements.length > maxFixedElem || !init.elements.every((e) => e is Expression)) return null;
  return _staysHere(init, spreadOk: true) == null ? null : init;
}

class _DeclFinder extends RecursiveAstVisitor<void> {
  _DeclFinder(this.v);
  final Element v;
  Expression? init;

  @override
  void visitVariableDeclaration(VariableDeclaration node) {
    if (identical(node.declaredFragment?.element.baseElement, v) && node.parent?.parent is VariableDeclarationStatement) init = node.initializer;
    super.visitVariableDeclaration(node);
  }
}

/// The local variable that the literal is the value of, when it holds that list for good and nothing but this function reads
/// it, and only at places: `final l = [...]` (or `var l`) that is never assigned, and whose every use is a read `l[k]`, `l.first`
/// or `l.last` in the same function (not in a closure). Any other use (a call that is given it, a return, a capture, a write
/// `l[k] = v`, a method of the list) could read or move an element at a place that the cells do not tell: null then.
///
/// [spreadOk]: the list may also be spread into a literal (`...l`) or be the value that an `if (l case [...])` matches.
Element? _staysHere(TypedLiteral e, {bool spreadOk = false, bool map = false}) {
  final decl = e.parent;
  if (decl is! VariableDeclaration || !identical(decl.initializer, e) || decl.parent?.parent is! VariableDeclarationStatement) return null;
  final v = decl.declaredFragment?.element.baseElement;
  final body = e.thisOrAncestorOfType<FunctionBody>();
  if (v == null || body == null) return null;
  final _Uses uses = map ? _MapUses(v, body) : _ListUses(v, body, spreadOk);
  body.accept(uses);
  return uses.ok ? v : null;
}

/// The visitor that decides whether a local variable's literal keeps its cells (_staysHere): [ok] turns false at a use that could
/// read or move a cell where the cells do not tell.
abstract class _Uses extends RecursiveAstVisitor<void> {
  bool ok = true;
}

class _ListUses extends _Uses {
  _ListUses(this.v, this.body, this.spreadOk);

  final Element v;
  final FunctionBody body;
  final bool spreadOk;

  @override
  void visitSimpleIdentifier(SimpleIdentifier node) {
    if (!identical(node.element?.baseElement, v)) return;
    if (!identical(node.thisOrAncestorOfType<FunctionBody>(), body) || !_placeRead(node, spreadOk)) ok = false;
  }

  static bool _placeRead(SimpleIdentifier node, bool spreadOk) {
    final p = node.parent;
    bool firstLast(SimpleIdentifier name) => (name.name == 'first' || name.name == 'last') && !name.inSetterContext();
    return switch (p) {
      IndexExpression() => identical(p.target, node) && !p.inSetterContext(),
      PrefixedIdentifier() => identical(p.prefix, node) && firstLast(p.identifier),
      PropertyAccess() => identical(p.target, node) && firstLast(p.propertyName),
      // `...l` of a list literal: the places are read one by one when the literal is lowered (_collection)
      SpreadElement() => spreadOk && identical(p.expression, node),
      // `if (l case [...])`: a list pattern reads the places and the rest (patterns.dart)
      IfStatement() => spreadOk && identical(p.expression, node) && p.caseClause?.guardedPattern.pattern is ListPattern,
      IfElement() => spreadOk && identical(p.expression, node) && p.caseClause?.guardedPattern.pattern is ListPattern,
      _ => false,
    };
  }
}

/// The list literal that `if (l case [..., ...rest, ...])` matches, when it is known (_listOf): the list pattern is the whole
/// pattern of the case, and `l` a local list literal that stays here.
ListLiteral? _matchedLiteral(ListPattern p) {
  final x = _caseValue(p);
  return x == null ? null : _listOf(x);
}

/// The value of `if (x case pattern)` (an `if` statement or element) when the pattern is the whole pattern of the case.
Expression? _caseValue(DartPattern p) {
  final g = p.parent;
  final c = g is GuardedPattern ? g.parent : null;
  if (c is! CaseClause) return null;
  return switch (c.parent) {
    IfStatement(:final expression) => expression,
    IfElement(:final expression) => expression,
    _ => null,
  };
}

/// The key of an entry of a map: the k+1 of the cell when it is an integer literal (of type int) in [0, maxFixedElem), 0 otherwise.
int _constKey(Expression idx) {
  var e = idx;
  while (e is ParenthesizedExpression) {
    e = e.expression;
  }
  final k = e is IntegerLiteral && (e.staticType?.isDartCoreInt ?? false) ? e.value : null;
  return k == null || k < 0 || k >= maxFixedElem ? 0 : k + 1;
}

/// Whether the elements of a map literal have a cell of their own by the key (the map holds the cells of its keys, as a list does
/// by its places): every entry has a different constant integer key (_constKey, at most maxFixedElem entries), and the map is the
/// value of a local variable that stays here (_MapUses): only a read `m[k]` with a constant key and the whole pattern of an
/// `if (m case {k: …})` with constant keys read it, so that the cell of a key holds what the literal puts at that key and nothing
/// else (no write, no `remove`, no call that is given the map, no other key).
bool _mapCells(TypedLiteral e) => _mapShape(e) && _staysHere(e, map: true) != null;

bool _mapShape(TypedLiteral e) {
  if (e is! SetOrMapLiteral || !e.isMap || e.elements.isEmpty || e.elements.length > maxFixedElem) return false;
  final seen = <int>{};
  for (final el in e.elements) {
    if (el is! MapLiteralEntry) return false;
    final k1 = _constKey(el.key);
    if (k1 == 0 || !seen.add(k1)) return false;
  }
  return true;
}

class _MapMemo {
  _MapMemo(this.literal);
  final SetOrMapLiteral? literal;
}

/// What _mapOf found for a variable (it walks the whole function body, and every read of the map asks again).
final _mapMemo = Expando<_MapMemo>('mapOf');

/// The map literal that a local variable holds for good, when its keys have cells (_mapCells); null otherwise.
///
/// The literal that the memo keeps may be a node of an AST resolved earlier (the same file is resolved again with
/// `getResolvedUnit`, and the memo of the variable stays); it is not the node of the unit being read. The callers only
/// look at whether the result is null, so that is enough.
SetOrMapLiteral? _mapOf(Expression x) {
  while (x is ParenthesizedExpression) {
    x = x.expression;
  }
  if (x is! SimpleIdentifier) return null;
  final v = x.element?.baseElement;
  final body = x.thisOrAncestorOfType<FunctionBody>();
  if (v == null || body == null) return null;
  final memo = _mapMemo[v];
  if (memo != null) return memo.literal;
  final finder = _DeclFinder(v);
  body.accept(finder);
  final init = finder.init;
  final lit = init is SetOrMapLiteral && _mapCells(init) ? init : null;
  _mapMemo[v] = _MapMemo(lit);
  return lit;
}

/// The uses of a local map variable that leave the cells of its keys as the literal made them: a read `m[k]` with a constant
/// integer key, and `if (m case {k: …, …})` with constant integer keys, in the function itself (not in a closure). Any other use
/// (a write, `remove`, a call that is given the map, a return, a capture, a read with another key) null the cells.
class _MapUses extends _Uses {
  _MapUses(this.v, this.body);

  final Element v;
  final FunctionBody body;

  @override
  void visitSimpleIdentifier(SimpleIdentifier node) {
    if (!identical(node.element?.baseElement, v)) return;
    if (!identical(node.thisOrAncestorOfType<FunctionBody>(), body) || !_cellRead(node)) ok = false;
  }

  static bool _cellRead(SimpleIdentifier node) {
    final p = node.parent;
    bool mapCase(CaseClause? c) {
      final pat = c?.guardedPattern.pattern;
      return pat is MapPattern && pat.elements.every((x) => x is MapPatternEntry && _constKey(x.key) != 0);
    }
    return switch (p) {
      IndexExpression() => identical(p.target, node) && !p.inSetterContext() && _constKey(p.index) != 0,
      IfStatement() => identical(p.expression, node) && mapCase(p.caseClause),
      IfElement() => identical(p.expression, node) && mapCase(p.caseClause),
      _ => false,
    };
  }
}

/// Whether the elements of a set literal have a cell of their own: plain expressions (at most maxFixedElem), and the set is the
/// value of a local variable that only `first` and `last` read here (_staysHere). `first` and `last` read every cell (as they do
/// for a list), and a cell is read without the note of imprecise elements.
bool _setCells(TypedLiteral e, NodeList<CollectionElement> elements) =>
    e is SetOrMapLiteral && e.isSet && elements.length <= maxFixedElem && elements.every((x) => x is Expression) && _staysHere(e) != null;
