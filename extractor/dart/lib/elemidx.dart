part of 'lower.dart';

// Elements of a list that an index names by a constant have a cell of their own in the analysis (`ir.Instr.Index` of an
// index_load and an index_store, internal/taint/elemidx.go): k+1 for the element k when k is a small constant, 0 for any
// element. The same rule as Go's (internal/frontend/goir/elem.go). A map or a set has no position, and an element that a
// spread, an `if` or a `for` puts into a literal is not at a place that is known, so none of them gets an index.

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
