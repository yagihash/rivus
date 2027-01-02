// Lowering of a resolved function body to the neutral IR: a control flow
// graph of blocks with mutable locals and no φ functions. The core
// builds the SSA form.
//
// What is decided here (the spike that tried it is gone from the tree, it is in the history):
//  - a call that may throw, inside a try region, ends its block, with one edge
//    for the exception and one for the continuation;
//  - `finally` is copied once for every way out of the try;
//  - an `await` ends the block with an ordinary edge (suspension is not flow), and the block says that the function
//    suspends there (suspend): a call that is not awaited has not run what follows. A `yield` of an `async*` body
//    suspends in the same way;
//  - `&&`, `||`, `?:`, `??` are control flow, joined in a local;
//  - string interpolation is a chain of concatenations of the constant parts
//    and the expressions;
//  - a variable that a closure captures and anything assigns lives in a cell
//    (alloc, load, store); the other variables are locals.
import 'package:analyzer/dart/ast/ast.dart' hide Block;
import 'package:analyzer/dart/ast/ast.dart' as ast show Block;
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/ast/visitor.dart';
import 'package:analyzer/dart/constant/value.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/nullability_suffix.dart';
import 'package:analyzer/dart/element/type.dart';
import 'package:analyzer/dart/element/type_system.dart';
import 'package:analyzer/src/dart/element/type_system.dart' show TypeSystemImpl;

import 'irjson.dart';
import 'names.dart';
import 'program.dart';

part 'constint.dart';
part 'dyntype.dart';
part 'elemidx.dart';
part 'elemsout.dart';
part 'exprs.dart';
part 'patterns.dart';
part 'switches.dart';

class _Try {
  _Try({this.catches, this.fin});
  final NodeList<CatchClause>? catches;
  final ast.Block? fin;
  Blk? dispatch; // where exceptions of the try body go
  Blk? unwind; // the finally, for an exception that no clause takes
}

class _Jump {
  _Jump(this.labels, this.breakTo, this.continueTo, this.depth, {this.unlabeledBreak = true});
  final Set<String> labels;
  /// An unlabeled `break` leaves the innermost loop or switch: a labeled block is not one.
  final bool unlabeledBreak;
  final Blk breakTo;
  final Blk? continueTo;
  final int depth; // the handlers above this depth run their finally
}

/// What a closure asks of the function around it: a variable, or `this`.
final Object thisKey = Object();

class FnLower {
  FnLower(this.prog, this.unit, this.out, {this.parent, this.cells = const {}, this.assigned = const {}});

  final Program prog;
  final UnitInfo unit;
  final FuncOut out;
  final FnLower? parent;

  /// The elements held in cells (captured, and assigned after their
  /// declaration), decided for the outermost function.
  final Set<Object> cells;
  final Set<Object> assigned;

  final Map<Object, int> vars = {}; // variable (or thisKey) -> local
  final Map<Object, int> cellVars = {}; // variable -> local holding its cell
  final List<Object> captures = []; // what the closure takes from outside
  final Map<Object, int> captureLocal = {};
  // a local function that calls itself by its name: the element of the name, the function, and the places that make the
  // closure again (their arguments are what the closure captures, known when the body is lowered)
  Object? selfKey;
  String? selfFunc;
  // the `late` variables of this function that have an initializer: the function of it, and what it takes from here
  final Map<Object, (String, List<Object>)> _lates = {};
  final List<Instr> _selfMakes = [];
  final _handlers = <_Try>[];
  final _jumps = <_Jump>[];
  var _pendingLabels = <String>{};
  final caught = <int>[]; // the exceptions of the catch clauses we are in
  int? cascade; // the value a cascade section works on
  int? generated; // the collection a generator (sync*, async*) yields into
  bool asyncGenerator = false; // an `async*` body
  Blk? cur;
  Instr? _lastCall;
  // The calls of a `d.m(x)` on a `dynamic` that meet in [result] (_either): `await` of it belongs to each of them.
  ({int result, List<Instr> calls})? _lastDynCalls;
  int _closures = 0;

  // --- plumbing -----------------------------------------------------------

  Blk newBlock() {
    final b = Blk(out.blocks.length);
    out.blocks.add(b);
    return b;
  }

  int local(String name, DartType? t) {
    out.locals.add(Local(name, typeId(t), typeClass(t)));
    return out.locals.length - 1;
  }

  int tmp(DartType? t) => local('', t);

  Pos pos(AstNode n, [int? offset]) => unit.pos(n, offset ?? n.offset);

  Instr emit(String op, {List<int> dsts = const [], List<int> args = const [], Pos at = Pos.none, Map<String, Object?> more = const {}}) {
    final i = <String, Object?>{
      'op': op,
      if (dsts.isNotEmpty) 'dsts': dsts,
      if (args.isNotEmpty) 'args': args,
      if (!at.isNone) 'pos': at.toJson(),
      ...more,
    };
    cur?.instrs.add(i);
    return i;
  }

  void jump(Blk to, {String kind = 'normal'}) {
    final c = cur;
    if (c == null) return;
    c.term = {'kind': 'jump'};
    c.succs.add(Edge(to.id, kind));
    cur = null;
  }

  void branch(int cond, Blk t, Blk f, Pos at) {
    final c = cur;
    if (c == null) return;
    c.term = {'kind': 'branch', 'cond': cond, if (!at.isNone) 'cond_pos': at.toJson()};
    c.succs
      ..add(Edge(t.id, 'true'))
      ..add(Edge(f.id, 'false'));
    cur = null;
  }

  /// Ends the block where an `async` function waits: control may go back to the caller here, and what follows runs later.
  void suspend() {
    final c = cur;
    final next = newBlock();
    jump(next);
    c?.term!['suspends'] = true;
    cur = next;
  }

  Blk? _exceptionTarget(int depth) {
    for (var i = depth - 1; i >= 0; i--) {
      final t = _handlers[i];
      if (t.catches != null && t.catches!.isNotEmpty) return t.dispatch ??= newBlock();
      if (t.fin != null) return t.unwind ??= newBlock();
    }
    return null;
  }

  /// The call just emitted may throw: inside a try region it ends its block.
  void mayThrow() {
    final c = cur;
    if (c == null) return;
    final to = _exceptionTarget(_handlers.length);
    if (to == null) return;
    final next = newBlock();
    c.term = {'kind': 'jump'};
    c.succs
      ..add(Edge(next.id, 'normal'))
      ..add(Edge(to.id, 'exception'));
    cur = next;
  }

  void ret(List<int> values, Pos at) {
    if (generated != null && values.isEmpty) values = [generated!];
    runFinallies(0);
    final c = cur;
    if (c == null) return;
    c.term = {'kind': 'return', if (values.isNotEmpty) 'values': values, if (!at.isNone) 'pos': at.toJson()};
    cur = null;
  }

  void thr(int value, Pos at) {
    final c = cur;
    if (c == null) return;
    c.term = {'kind': 'throw', 'values': [value], if (!at.isNone) 'pos': at.toJson()};
    final to = _exceptionTarget(_handlers.length);
    if (to != null) c.succs.add(Edge(to.id, 'exception'));
    cur = null;
  }

  /// Runs the finally blocks between here and the given depth, innermost
  /// first. The finally is copied for each way out of the try.
  void runFinallies(int downTo) {
    for (var i = _handlers.length - 1; i >= downTo && cur != null; i--) {
      final fin = _handlers[i].fin;
      if (fin == null) continue;
      final saved = List<_Try>.of(_handlers);
      _handlers.removeRange(i, _handlers.length);
      stmt(fin);
      _handlers
        ..clear()
        ..addAll(saved);
    }
  }

  // --- constants ----------------------------------------------------------

  int constant(String kind, String value, DartType? t, Pos at) {
    final d = tmp(t);
    emit('const', dsts: [d], at: at, more: {
      'const': {'kind': kind, if (value.isNotEmpty) 'value': value}
    });
    return d;
  }

  int nilConst(Pos at) => constant('nil', '', null, at);

  // --- entry --------------------------------------------------------------

  /// Lowers a function. [params] are the declared parameters, the receiver
  /// first for a method.
  void lowerBody({
    required List<(Object, String, DartType?)> params,
    required FunctionBody? body,
    required Pos at,
    List<Statement> prologue = const [],
    void Function()? preamble,
  }) {
    cur = newBlock();
    _bindParams(params, at);
    preamble?.call();
    if (body != null && body.isGenerator) {
      // What a generator yields is its result: a collection of the values.
      final g = tmp(null);
      out.locals[g] = Local('', '', 'container');
      emit('alloc', dsts: [g], at: at, more: {'type': 'generated', 'class': 'container'});
      generated = g;
      asyncGenerator = body.isAsynchronous;
    }
    if (body is BlockFunctionBody) {
      stmt(body.block);
      // the end of a generator gives back what it yielded: the note of that hop says where
      if (cur != null) ret([], body.isGenerator ? pos(body) : Pos.none);
    } else if (body is ExpressionFunctionBody) {
      final v = expr(body.expression);
      ret([v], pos(body.expression));
    } else {
      if (cur != null) ret([], Pos.none);
    }
    finishCaptures();
  }

  void _bindParams(List<(Object, String, DartType?)> params, Pos at) {
    for (var i = 0; i < params.length; i++) {
      final (key, name, t) = params[i];
      final l = local(name, t);
      out.params.add(Param(name, typeId(t), typeClass(t), displayType(t)));
      final byDefault = _defaultOf(key);
      emit('param', dsts: [l], at: at, more: {'index': i, if (byDefault != null) 'const': byDefault});
      if (key is FormalParameterElement) _usedByDefault(key.constantInitializer, at);
      bind(key, l);
    }
  }

  /// A default value is written only when it is a literal (_defaultOf), so no instruction says that a function it names (itself, or
  /// in a list, a map, a record or a const object) is used as a value: code that reads the parameter calls it with what it likes,
  /// which the core has to know. A copy of the function says so.
  void _usedByDefault(Expression? byDefault, Pos at) {
    final found = _NamedFunctions();
    byDefault?.accept(found);
    for (final fn in found.functions) {
      final named = tmp(null);
      emit('make_closure', dsts: [named], args: const [], at: at, more: {'func': funcId(fn)});
      // (a use: a closure that nothing takes is no instruction of the graph)
      emit('copy', dsts: [tmp(null)], args: [named], at: at);
    }
  }

  /// The default of an optional parameter, when it is a bool, an int or a string; null for none and for another value.
  static Map<String, String>? _defaultOf(Object key) {
    if (key is! FormalParameterElement || !key.hasDefaultValue) return null;
    return _literalOf(key.computeConstantValue());
  }

  /// The constant as the IR writes it, when it is a bool, an int or a string; null for none and for another value.
  static Map<String, String>? _literalOf(DartObject? v) {
    if (v == null) return null;
    final b = v.toBoolValue();
    if (b != null) return {'kind': 'bool', 'value': '$b'};
    final i = v.toIntValue();
    if (i != null) return {'kind': 'int', 'value': '$i'};
    final s = v.toStringValue();
    if (s != null) return {'kind': 'string', 'value': s};
    return null;
  }

  /// Lowers a function that has no body to read: the code is made by [body]
  /// (the initializer of a variable; the constructor that a type has without writing it,
  /// which takes [params]).
  void lowerInit({required Pos at, required void Function() body, List<(Object, String, DartType?)> params = const []}) {
    cur = newBlock();
    _bindParams(params, at);
    body();
    if (cur != null) ret([], Pos.none);
    finishCaptures();
  }

  /// A parameter or a variable that is held in a cell lives behind a pointer.
  void bind(Object key, int l) {
    if (cells.contains(key) && assigned.contains(key)) {
      final c = tmp(null);
      out.locals[c] = Local('', '', 'pointer');
      emit('alloc', dsts: [c], more: {'type': 'cell', 'class': out.locals[l].cls});
      emit('store', args: [c, l]);
      cellVars[key] = c;
    } else {
      vars[key] = l;
    }
  }

  /// The captured values of a closure are parameters after the declared ones.
  void finishCaptures() {
    final first = out.blocks.first;
    final at = <Instr>[];
    final declared = out.params.length;
    for (var i = 0; i < captures.length; i++) {
      final key = captures[i];
      final l = captureLocal[key]!;
      final isCell = cellVars.containsKey(key);
      final cl = out.locals[l];
      out.params.add(Param(cl.name, cl.type, cl.cls, '', captured: true));
      at.add({'op': 'param', 'dsts': [l], 'index': declared + i});
      if (isCell) {
        // the captured value is the cell itself
      }
    }
    first.instrs.insertAll(0, at);
    // the closure that a local function makes of itself takes what it has captured (the parameters after the declared ones)
    for (final m in _selfMakes) {
      final args = [for (final key in captures) captureLocal[key]!];
      if (args.isNotEmpty) m['args'] = args;
    }
  }

  // --- variables ----------------------------------------------------------

  /// The local that holds the value (or the cell) of a variable, asking the
  /// function around when it is not ours.
  int? _lookup(Object key, DartType? t, {required bool wantCell}) {
    if (vars.containsKey(key) && !wantCell) return vars[key];
    if (selfKey != null && key == selfKey && !wantCell && !vars.containsKey(key)) {
      // a closure inside the local function takes the function itself (the call of its own name from a closure in its body)
      final d = tmp(t);
      _selfMakes.add(emit('make_closure', dsts: [d], more: {'func': selfFunc}));
      return d;
    }
    if (cellVars.containsKey(key)) return cellVars[key];
    if (vars.containsKey(key)) return vars[key];
    final p = parent;
    if (p == null) return null;
    // Ask the function around: it holds the value, or the cell.
    final outer = p._lookup(key, t, wantCell: wantCell);
    if (outer == null) return null;
    final isCell = p.cellVars.containsKey(key) || (p.captureLocal.containsKey(key) && p.cellVars.containsKey(key));
    if (!captureLocal.containsKey(key)) {
      final l = local('', t);
      // when the use that captures it names no type (an implicit `this`), the captured value has the type and the class it has around: a pointer read as "other" stands for no object. A named type is kept: it can be a promoted one, better than the declared
      if (!isCell && t == null) out.locals[l] = Local('', p.out.locals[outer].type, p.out.locals[outer].cls);
      captureLocal[key] = l;
      captures.add(key);
      if (isCell) {
        out.locals[l] = Local('', '', 'pointer');
        cellVars[key] = l;
      } else {
        vars[key] = l;
      }
    }
    return captureLocal[key];
  }

  (String, List<Object>)? _lateOf(Object key) => _lates[key] ?? parent?._lateOf(key);

  /// A condition that says nothing: no guard of a summary comes from it and it has no place (it is no check); [name] only
  /// gives it something to compare.
  int unknown(String name) {
    final c = local('', null);
    out.locals[c] = Local('', 'dart:core#bool', 'bool');
    emit('binop', dsts: [c], args: [nilConst(Pos.none), constant('string', name, null, Pos.none)], at: Pos.none, more: {'operator': 'is'});
    return c;
  }

  /// `late T x = e;`: `e` runs at the first read of `x`, with what the variables hold then, so it is a function of its own
  /// that a read calls with what they are at the read ([_runLate]).
  void _declareLate(LocalVariableElement el, VariableDeclaration v, Expression init) {
    declare(el.baseElement, v.name.lexeme, el.type, null, pos(v));
    final (id, child) = _nested(this, v, (child, at) {
      child.lowerInit(at: at, body: () {
        final value = child.expr(init);
        child.ret([value], child.pos(init));
      });
    });
    // noted after the function is lowered: a read of `x` inside it is a read of the variable
    _lates[el.baseElement] = (id, child.captures);
  }

  /// Which read is the first one is not known: at every read the initializer runs or not, and the variable holds what it gave
  /// or what it held before.
  void _runLate(Object key, (String, List<Object>) late, DartType? t, Pos at) {
    if (cur == null) return;
    final c = unknown('late');
    final run = newBlock();
    final join = newBlock();
    branch(c, run, join, Pos.none);
    cur = run;
    final (id, captures) = late;
    final fn = _makeClosure(this, id, captures, null, at);
    final r = tmp(t);
    emit('call', dsts: [r], args: [fn], at: at, more: {
      'callee': {'kind': 'value'}
    });
    mayThrow();
    writeVar(key, t, r, at);
    jump(join);
    cur = join;
  }

  int readVar(Object key, DartType? t, Pos at) {
    final late = _lateOf(key);
    if (late != null) _runLate(key, late, t, at);
    if (selfKey != null && key == selfKey && !vars.containsKey(key)) {
      // the name of a local function, inside its own body (a recursive call): the function itself
      final d = tmp(t);
      _selfMakes.add(emit('make_closure', dsts: [d], at: at, more: {'func': selfFunc}));
      return d;
    }
    final l = _lookup(key, t, wantCell: false);
    if (l == null) {
      // a variable that the lowering does not know: a mistake of the extractor, said
      emit('unsupported', at: at, more: {'reason': 'a variable that the extractor does not know ($key)'});
      return nilConst(at);
    }
    if (cellVars.containsKey(key)) {
      final d = tmp(t);
      emit('load', dsts: [d], args: [cellVars[key]!], at: at);
      return d;
    }
    return l;
  }

  void writeVar(Object key, DartType? t, int value, Pos at) {
    final l = _lookup(key, t, wantCell: false);
    if (l == null) return;
    if (cellVars.containsKey(key)) {
      emit('store', args: [cellVars[key]!, value], at: at);
    } else {
      emit('copy', dsts: [l], args: [value], at: at);
    }
  }

  void declare(Object key, String name, DartType? t, int? init, Pos at) {
    final l = local(name, t);
    if (init != null) {
      emit('copy', dsts: [l], args: [init], at: at);
    } else {
      emit('const', dsts: [l], at: at, more: {
        'const': {'kind': 'nil'}
      });
    }
    bind(key, l);
  }

  // --- statements ---------------------------------------------------------

  void stmt(Statement s) {
    if (cur == null) return;
    switch (s) {
      case ast.Block():
        for (final x in s.statements) {
          stmt(x);
        }
      case ExpressionStatement():
        expr(s.expression);
      case VariableDeclarationStatement():
        for (final v in s.variables.variables) {
          final init = v.initializer;
          final el = v.declaredFragment?.element;
          if (el is LocalVariableElement && el.isLate && init != null) {
            _declareLate(el, v, init);
            continue;
          }
          final value = init == null ? null : expr(init);
          if (el == null) continue;
          declare(el.baseElement, v.name.lexeme, el.type, value, pos(v));
        }
      case IfStatement():
        _if(s);
      case ForStatement():
        _for(s);
      case WhileStatement():
        _while(s.condition, s.body);
      case DoStatement():
        _do(s);
      case ReturnStatement():
        final e = s.expression;
        final v = e == null ? null : expr(e);
        ret(v == null ? [] : [v], pos(s));
      case BreakStatement():
        _breakOrContinue(s.label?.name.lexeme, isBreak: true);
      case ContinueStatement():
        _breakOrContinue(s.label?.name.lexeme, isBreak: false);
      case LabeledStatement():
        for (final l in s.labels) {
          _pendingLabels.add(l.name.lexeme);
        }
        final inner = s.statement;
        if (inner is ForStatement || inner is WhileStatement || inner is DoStatement || inner is SwitchStatement) {
          stmt(inner);
          _pendingLabels = {};
        } else {
          // a labeled block (`done: { ... break done; ... }`): the break goes to what follows it
          final labels = _takeLabels();
          final after = newBlock();
          _jumps.add(_Jump(labels, after, null, _handlers.length, unlabeledBreak: false));
          stmt(inner);
          _jumps.removeLast();
          jump(after);
          cur = _reached(after) ? after : null;
        }
      case TryStatement():
        _try(s);
      case SwitchStatement():
        _switch(s);
      case YieldStatement():
        final v = expr(s.expression);
        if (s.star != null) {
          // `yield* xs;` yields every element of xs, one by one
          _iterationCall(s.expression, at: pos(s));
          final it = tmp(null);
          emit('call', dsts: [it], args: [v], at: pos(s), more: {
            'callee': {'kind': 'static', 'symbol': 'iter.start'},
          });
          final ok = local('', null);
          final k = local('', null);
          final e = local('', null);
          out.locals[ok] = Local('', 'dart:core#bool', 'bool');
          emit('call', dsts: [ok, k, e], args: [it], at: pos(s), more: {
            'callee': {'kind': 'static', 'symbol': 'iter.next'},
          });
          _yield(e, s);
        } else {
          _yield(v, s);
        }
      case PatternVariableDeclarationStatement():
        final d = s.declaration;
        final v = expr(d.expression);
        final miss = newBlock();
        bindPattern(d.pattern, v, miss);
        // a pattern that does not match throws
        final matched = newBlock();
        jump(matched);
        cur = miss;
        thr(constant('string', 'pattern did not match', null, pos(s)), pos(s));
        cur = matched;
      case EmptyStatement():
        break;
      case AssertStatement():
        // the condition runs (in a checked mode): a call in it can reach a sink, or change
        // what the program holds. When it does not hold, the message is evaluated and thrown
        // (an AssertionError, whose message a catch reads); the edge of "it holds" goes on.
        final ok = newBlock();
        final bad = newBlock();
        cond(s.condition, ok, bad);
        cur = bad;
        final m = s.message;
        thr(m != null ? expr(m) : constant('string', 'assertion failed', null, pos(s)), pos(s));
        cur = ok;
      case FunctionDeclarationStatement():
        final fd = s.functionDeclaration;
        final el = fd.declaredFragment?.element;
        final clo = closure(fd.functionExpression, name: fd.name.lexeme, selfKey: el?.baseElement);
        if (el != null) declare(el.baseElement, fd.name.lexeme, el.type, clo, pos(fd));
      default:
        emit('unsupported', at: pos(s), more: {'reason': 'statement ${s.runtimeType}'});
    }
  }

  void _yield(int v, YieldStatement s) {
    // The value goes into the result of the generator, where whoever reads
    // the stream or the iterable finds it; then the function gives control back.
    final g = generated;
    if (g != null) {
      final i = constant('int', '0', null, pos(s));
      emit('index_store', args: [g, i, v], at: pos(s));
    }
    // An `async*` body waits at a `yield` as at an `await`: a call that it did not await goes on meanwhile. A `sync*` body
    // handles no event at a `yield` (its consumer asks for the next value); a consumer that awaits between two values is not
    // seen from here.
    if (asyncGenerator) {
      suspend();
    } else {
      final next = newBlock();
      jump(next);
      cur = next;
    }
  }

  Set<String> _takeLabels() {
    final l = _pendingLabels;
    _pendingLabels = {};
    return l;
  }

  void _if(IfStatement s) {
    final thenB = newBlock();
    final elseB = newBlock();
    final join = newBlock();
    final cc = s.caseClause;
    if (cc != null) {
      // if (value case pattern when guard)
      final v = expr(s.expression);
      bindGuarded(cc.guardedPattern, v, elseB);
      jump(thenB);
    } else {
      cond(s.expression, thenB, elseB);
    }
    cur = thenB;
    stmt(s.thenStatement);
    jump(join);
    cur = elseB;
    final e = s.elseStatement;
    if (e != null) stmt(e);
    jump(join);
    cur = _reached(join) ? join : null;
  }

  bool _reached(Blk b) => out.blocks.any((x) => x.succs.any((e) => e.to == b.id));

  void _while(Expression c, Statement body) {
    final labels = _takeLabels();
    final head = newBlock();
    final bodyB = newBlock();
    final after = newBlock();
    jump(head);
    cur = head;
    cond(c, bodyB, after);
    cur = bodyB;
    _jumps.add(_Jump(labels, after, head, _handlers.length));
    stmt(body);
    _jumps.removeLast();
    jump(head, kind: 'back');
    cur = _reached(after) ? after : null;
  }

  void _do(DoStatement s) {
    final labels = _takeLabels();
    final bodyB = newBlock();
    final test = newBlock();
    final after = newBlock();
    jump(bodyB);
    cur = bodyB;
    _jumps.add(_Jump(labels, after, test, _handlers.length));
    stmt(s.body);
    _jumps.removeLast();
    jump(test);
    cur = test;
    cond(s.condition, bodyB, after);
    cur = _reached(after) ? after : null;
  }

  void _for(ForStatement s) {
    final labels = _takeLabels();
    final parts = s.forLoopParts;
    switch (parts) {
      case ForPartsWithDeclarations():
        for (final v in parts.variables.variables) {
          final init = v.initializer;
          final value = init == null ? null : expr(init);
          final el = v.declaredFragment?.element;
          if (el != null) declare(el.baseElement, v.name.lexeme, el.type, value, pos(v));
        }
        classicFor(labels, parts.condition, parts.updaters, () => stmt(s.body));
      case ForPartsWithExpression():
        final i = parts.initialization;
        if (i != null) expr(i);
        classicFor(labels, parts.condition, parts.updaters, () => stmt(s.body));
      case ForPartsWithPattern():
        bindForPattern(parts.variables);
        classicFor(labels, parts.condition, parts.updaters, () => stmt(s.body));
      case ForEachPartsWithDeclaration():
        final it = expr(parts.iterable);
        final el = parts.loopVariable.declaredFragment?.element;
        forEachLoop(labels, it, () => stmt(s.body), s.awaitKeyword != null, (value) {
          if (el != null) declare(el.baseElement, parts.loopVariable.name.lexeme, el.type, value, pos(parts.loopVariable));
        }, at: pos(s), over: parts.iterable, declared: el?.type);
      case ForEachPartsWithIdentifier():
        final it = expr(parts.iterable);
        forEachLoop(labels, it, () => stmt(s.body), s.awaitKeyword != null, (value) => assign(parts.identifier, value), at: pos(s), over: parts.iterable, declared: _assignedType(parts.identifier));
      case ForEachPartsWithPattern():
        final it = expr(parts.iterable);
        forEachLoop(labels, it, () => stmt(s.body), s.awaitKeyword != null, (value) => bindLoopPattern(parts.pattern, value), at: pos(s), over: parts.iterable);
    }
  }

  /// `for (var (a, b) = e; ...)`: the pattern of the first part binds once, before the loop (it throws when it does not match, as a pattern declaration does).
  void bindForPattern(PatternVariableDeclaration d) {
    if (cur == null) return; // a position that is not reached: nothing is emitted
    final v = expr(d.expression);
    if (cur == null) return;
    final miss = newBlock();
    bindPattern(d.pattern, v, miss);
    final matched = newBlock();
    jump(matched);
    cur = miss;
    thr(constant('string', 'pattern did not match', null, pos(d)), pos(d));
    cur = matched;
  }

  void bindLoopPattern(DartPattern pattern, int value) {
    if (cur == null) return; // a position that is not reached: nothing is emitted
    final miss = newBlock();
    bindPattern(pattern, value, miss);
    final matched = newBlock();
    jump(matched);
    cur = miss;
    jump(matched);
    cur = matched;
  }

  void classicFor(Set<String> labels, Expression? c, NodeList<Expression> updaters, void Function() body) {
    final head = newBlock();
    final bodyB = newBlock();
    final update = newBlock();
    final after = newBlock();
    jump(head);
    cur = head;
    if (c != null) {
      cond(c, bodyB, after);
    } else {
      jump(bodyB);
    }
    cur = bodyB;
    _jumps.add(_Jump(labels, after, update, _handlers.length));
    body();
    _jumps.removeLast();
    jump(update);
    cur = update;
    for (final u in updaters) {
      expr(u);
    }
    jump(head, kind: 'back');
    cur = _reached(after) ? after : null;
  }

  /// A loop over a value whose type is `Iterable` asks it for its iterator, and the value may be what a `sync*` function made: its body runs
  /// as the loop goes on, and which one is not known here. A call at the expression says so (no code is chosen for it; it takes no value, so
  /// that a value in the iterable is not said to reach an unresolved call). An `await for` over a `Stream` (and a `yield*` of one, in an
  /// `async*` generator) is the same for an `async*` function: the call is at [at], the place the body is run from (the `await`, the `yield*`).
  void _iterationCall(Expression over, {Pos? at}) {
    final t = over.staticType;
    if (t is! InterfaceType) return;
    final lib = t.element.library.uri.toString();
    final String symbol;
    if (at != null && t.element.name == 'Stream' && lib == 'dart:async') {
      symbol = 'dart:async#Stream.await-for';
    } else if (at == null && t.element.name == 'Iterable' && lib == 'dart:core') {
      symbol = 'dart:core#Iterable.iterator';
    } else {
      return;
    }
    emit('call', args: [nilConst(at ?? pos(over))], at: at ?? pos(over), more: {
      'callee': {'kind': 'dynamic', 'symbol': symbol, 'candidates': <String>[]}
    });
  }

  /// The type of what an `Iterable` gives, when the static type [t] is one.
  static DartType? _iterableElement(DartType? t) {
    if (t is! InterfaceType) return null;
    for (final s in [t, ...t.allSupertypes]) {
      if (s.element.name == 'Iterable' && s.element.library.uri.toString() == 'dart:core' && s.typeArguments.length == 1) {
        return s.typeArguments.first;
      }
    }
    return null;
  }

  /// The declared type of the variable, field or top-level variable that a loop assigns by name.
  static DartType? _assignedType(SimpleIdentifier id) => switch (id.element) {
    VariableElement(:final type) => type,
    SetterElement(:final formalParameters) when formalParameters.length == 1 => formalParameters.first.type,
    _ => null,
  };

  /// The type of what a `Stream` gives, when the static type [t] is one.
  static DartType? _streamElement(DartType? t) {
    final stream = _bounded(t);
    if (stream is! InterfaceType) return null;
    for (final s in [stream, ...stream.allSupertypes]) {
      if (s.element.name == 'Stream' && s.element.library.uri.toString() == 'dart:async' && s.typeArguments.length == 1) {
        return s.typeArguments.first;
      }
    }
    return null;
  }

  /// [t], or for a type parameter its bound: what a value of the type is known to be.
  static DartType? _bounded(DartType? t) {
    while (t is TypeParameterType) {
      t = t.bound;
    }
    return t;
  }

  /// The members of `Stream` that hand out what the stream gives: one element, or a collection of all of them.
  static const _elementMembers = {'first', 'last', 'single', 'firstWhere', 'lastWhere', 'singleWhere', 'elementAt', 'reduce', 'toList', 'toSet'};

  /// The type of the value that a use of the member [member] of a receiver of the static type [receiver] receives from a
  /// stream, for the rules that name a type of value (`param_type`); null when it is not such a member of `Stream`.
  static InterfaceType? receivedByMember(ExecutableElement member, DartType? receiver) {
    final decl = member.enclosingElement;
    if (decl is! InterfaceElement || decl.name != 'Stream' || decl.library.uri.toString() != 'dart:async') return null;
    if (!_elementMembers.contains(member.name)) return null;
    final t = _bounded(_streamElement(receiver));
    return t is InterfaceType ? t : null;
  }

  /// [over] is the expression that is looped over, when it is known (for the call that the loop makes on it, see [_iterationCall]).
  void forEachLoop(Set<String> labels, int iterable, void Function() body, bool isAwait, void Function(int) bind, {Pos at = Pos.none, Expression? over, DartType? declared}) {
    if (over != null) _iterationCall(over, at: isAwait ? at : null);
    final custom = over == null || isAwait ? null : _customIterator(this, over, iterable, at);
    final it = tmp(null);
    emit('call', dsts: [it], args: [iterable], at: at, more: {
      'callee': {'kind': 'static', 'symbol': 'iter.start'},
    });
    final head = newBlock();
    final bodyB = newBlock();
    final after = newBlock();
    jump(head);
    cur = head;
    final ok = local('', null);
    final k = local('', null);
    // the element is typed when it is an object or a collection, so that what the loop body writes through it reaches the
    // element of the list (a value of a type that the engine has no class for stands for itself, a copy). What a stream gives is
    // typed only when its type may hide an object
    var et = over == null ? null : (isAwait ? _streamElement(over.staticType) : _iterableElement(over.staticType));
    if (isAwait && !mayHideObject(et)) et = null;
    final ec = typeClass(et);
    // an element that may hide an object says so: the engine looks for the object behind the slot it is read from
    final typed = ec == 'pointer' || ec == 'container' || mayHideObject(et);
    final v = local('', typed ? et : null);
    out.locals[ok] = Local('', 'dart:core#bool', 'bool');
    // the type of what an `await for` receives, for the rules that name a type of value (`param_type`): the loop variable is a local,
    // not a parameter. The declared type of the variable where the stream does not say (a `Stream<dynamic>`)
    var received = isAwait ? _bounded(_streamElement(over?.staticType)) : null;
    if (received is! InterfaceType) received = isAwait ? _bounded(declared) : null;
    emit('call', dsts: [ok, k, v], args: [it], at: at, more: {
      'callee': {'kind': 'static', 'symbol': 'iter.next'},
      if (isAwait) 'await': true,
      if (received is InterfaceType) 'type': typeId(received),
    });
    if (isAwait) suspend();
    branch(ok, bodyB, after, Pos.none);
    cur = bodyB;
    _jumps.add(_Jump(labels, after, head, _handlers.length));
    if (custom != null) {
      // the loop is also what the class's own iterator says it is: `moveNext` runs and `current` is the element (the value that the
      // models of `iter.next` give stays, for a value that is a list at run time though the static type is `Iterable`)
      final cv = _customStep(this, custom, over!, at, et);
      final w = local('', typed ? et : null);
      emit('copy', dsts: [w], args: [v], at: at);
      if (cv != null) emit('copy', dsts: [w], args: [cv], at: at);
      bind(w);
    } else {
      bind(v);
    }
    body();
    _jumps.removeLast();
    jump(head, kind: 'back');
    cur = _reached(after) ? after : null;
  }

  final List<(Map<String, Blk>, int)> _caseLabels = [];

  void _breakOrContinue(String? label, {required bool isBreak}) {
    if (label != null && !isBreak) {
      for (var i = _caseLabels.length - 1; i >= 0; i--) {
        final (labels, depth) = _caseLabels[i];
        final to = labels[label];
        if (to != null) {
          runFinallies(depth);
          jump(to);
          return;
        }
      }
    }
    _Jump? target;
    for (var i = _jumps.length - 1; i >= 0; i--) {
      final j = _jumps[i];
      if (label == null ? (isBreak ? j.unlabeledBreak : j.continueTo != null) : j.labels.contains(label)) {
        target = j;
        break;
      }
    }
    if (target == null) {
      // the target is not one that is known: what follows is not where the flow goes
      emit('unsupported', more: {'reason': '${isBreak ? 'break' : 'continue'} ${label ?? ''} to a place that is not known'});
      cur = null;
      return;
    }
    runFinallies(target.depth);
    final to = isBreak ? target.breakTo : (target.continueTo ?? target.breakTo);
    jump(to);
  }

  void _switch(SwitchStatement s) {
    final labels = _takeLabels();
    final subject = expr(s.expression);
    final after = newBlock();
    _jumps.add(_Jump(labels, after, null, _handlers.length));
    final bodies = [for (final _ in s.members) newBlock()];
    // `continue name;` goes to the case that has the label
    final caseLabels = <String, Blk>{};
    for (var i = 0; i < s.members.length; i++) {
      for (final lb in s.members[i].labels) {
        caseLabels[lb.name.lexeme] = bodies[i];
      }
    }
    _caseLabels.add((caseLabels, _handlers.length));
    Blk? defaultBody;
    for (var i = 0; i < s.members.length; i++) {
      final m = s.members[i];
      if (m is SwitchDefault) defaultBody = bodies[i];
    }
    for (var i = 0; i < s.members.length; i++) {
      final m = s.members[i];
      if (m is SwitchCase) {
        final test = expr(m.expression);
        final eq = local('', null);
        out.locals[eq] = Local('', 'dart:core#bool', 'bool');
        emit('binop', dsts: [eq], args: [subject, test], at: pos(m), more: {'operator': '=='});
        final miss = newBlock();
        branch(eq, bodies[i], miss, pos(m));
        cur = miss;
      } else if (m is SwitchPatternCase) {
        final miss = newBlock();
        bindGuarded(m.guardedPattern, subject, miss);
        jump(bodies[i]);
        cur = miss;
      }
    }
    jump(defaultBody ?? after);
    for (var i = 0; i < s.members.length; i++) {
      cur = bodies[i];
      for (final st in s.members[i].statements) {
        stmt(st);
      }
      // A case that is empty goes on to the next one (`case 1: case 2: ...`); one that is not ends
      // at the end of the switch (Dart 3 does not fall through, and before it the analyzer rejected it).
      jump(i + 1 < bodies.length && s.members[i].statements.isEmpty ? bodies[i + 1] : after);
    }
    _caseLabels.removeLast();
    _jumps.removeLast();
    cur = _reached(after) ? after : null;
  }

  void _try(TryStatement s) {
    final t = _Try(catches: s.catchClauses, fin: s.finallyBlock);
    final after = newBlock();
    _handlers.add(t);
    stmt(s.body);
    _handlers.removeLast();
    // normal exit of the body
    if (cur != null) {
      final fin = s.finallyBlock;
      if (fin != null) {
        final saved = List<_Try>.of(_handlers);
        stmt(fin);
        _handlers
          ..clear()
          ..addAll(saved);
      }
      jump(after);
    }
    // an exception in the body: the catch clauses
    if (t.dispatch != null) {
      cur = t.dispatch;
      final exc = tmp(null);
      emit('exception_value', dsts: [exc]);
      caught.add(exc);
      // a throw in a clause runs the finally: the same handler for every clause, and
      // the block it makes is the one that the try makes at its end
      final inClause = _Try(fin: s.finallyBlock);
      _handlers.add(inClause);
      for (final c in s.catchClauses) {
        final body = newBlock();
        final next = newBlock();
        final type = c.exceptionType;
        if (type == null) {
          jump(body);
        } else {
          final test = local('', null);
          out.locals[test] = Local('', 'dart:core#bool', 'bool');
          final tn = constant('string', type.toSource(), null, pos(c));
          emit('binop', dsts: [test], args: [exc, tn], at: pos(c), more: {'operator': 'is'});
          branch(test, body, next, pos(c));
        }
        cur = body;
        final ep = c.exceptionParameter;
        final el = ep?.declaredFragment?.element;
        if (ep != null && el != null) declare(el.baseElement, ep.name.lexeme, el.type, exc, pos(c));
        final sp = c.stackTraceParameter;
        final sel = sp?.declaredFragment?.element;
        if (sp != null && sel != null) declare(sel.baseElement, sp.name.lexeme, sel.type, null, pos(c));
        stmt(c.body);
        _handlers.removeLast();
        if (cur != null) {
          final fin = s.finallyBlock;
          if (fin != null) {
            final saved = List<_Try>.of(_handlers);
            stmt(fin);
            _handlers
              ..clear()
              ..addAll(saved);
          }
          jump(after);
        }
        _handlers.add(inClause);
        cur = type == null ? null : next;
        if (type == null) break;
      }
      _handlers.removeLast();
      caught.removeLast();
      if (inClause.unwind != null) t.unwind ??= inClause.unwind;
      // no clause took the exception: it goes on, after the finally
      if (cur != null) {
        final fin = s.finallyBlock;
        if (fin != null) stmt(fin);
        thr(exc, Pos.none);
      }
    }
    // an exception that no clause covers, with only a finally
    if (t.unwind != null) {
      cur = t.unwind;
      final exc = tmp(null);
      emit('exception_value', dsts: [exc]);
      final fin = s.finallyBlock;
      if (fin != null) stmt(fin);
      thr(exc, Pos.none);
    }
    cur = _reached(after) ? after : null;
  }

  // --- conditions ---------------------------------------------------------

  /// Branches to [t] or [f] on the value of the condition.
  void cond(Expression e, Blk t, Blk f) {
    var x = e;
    while (x is ParenthesizedExpression) {
      x = x.expression;
    }
    if (x is BinaryExpression && x.operator.type == TokenType.AMPERSAND_AMPERSAND) {
      final mid = newBlock();
      cond(x.leftOperand, mid, f);
      cur = mid;
      cond(x.rightOperand, t, f);
      return;
    }
    if (x is BinaryExpression && x.operator.type == TokenType.BAR_BAR) {
      final mid = newBlock();
      cond(x.leftOperand, t, mid);
      cur = mid;
      cond(x.rightOperand, t, f);
      return;
    }
    if (x is PrefixExpression && x.operator.type == TokenType.BANG) {
      cond(x.operand, f, t);
      return;
    }
    final v = expr(x);
    branch(v, t, f, pos(x));
  }

  // --- expressions --------------------------------------------------------

  /// Lowers an expression and returns the local that holds its value.
  int expr(Expression e) => lowerExpr(this, e);

  void assign(Expression target, int value) => lowerAssign(this, target, value);

  /// A closure: its own function, made here.
  int closure(FunctionExpression fe, {String? name, Object? selfKey}) => lowerClosure(this, fe, name: name, selfKey: selfKey);

  int nextClosure() => ++_closures;
}

/// The functions that an expression names as values (a const expression calls none, but for const constructors).
class _NamedFunctions extends RecursiveAstVisitor<void> {
  final functions = <ExecutableElement>[];

  @override
  void visitSimpleIdentifier(SimpleIdentifier node) {
    final el = node.element;
    if (el is TopLevelFunctionElement || el is MethodElement && el.isStatic || el is ConstructorElement && node.parent is DotShorthandPropertyAccess) {
      functions.add(el as ExecutableElement);
    }
  }

  @override
  void visitConstructorReference(ConstructorReference node) {
    final ctor = node.constructorName.element;
    if (ctor != null) functions.add(ctor);
  }
}
