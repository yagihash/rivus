// The program being extracted: the units, the texts the core will ask for,
// and the things that need the whole program (the classes, for the call
// graph).
import 'package:analyzer/dart/ast/ast.dart';
import 'package:analyzer/dart/ast/token.dart';
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/source/line_info.dart';

import 'functypes.dart';
import 'irjson.dart';
import 'names.dart';

/// The key of the table of methods: the name of the member. A getter and a setter have the same name (the rules speak
/// of the field), but they are two functions: a call of the getter (`a.x`) must not reach the body of the setter
/// (`a.x = v`), nor the other way round, so the setter's key has an "=" after the name. The name of an operator is
/// kept as it is: `==`, `<=`, `>=` and `[]=` are not `<`, `>` or `[]` with an "=" taken off.
String memberKey(Element base) {
  final name = base.name ?? '';
  if (base is SetterElement) return '${name.endsWith('=') ? name.substring(0, name.length - 1) : name}=';
  return name;
}

/// The field that [el] reads, when it is an instance field with storage that is set once: `final` and not `late`.
FieldElement? _setOnce(Element? el) {
  final v = el is PropertyAccessorElement && el.isOriginVariable ? el.variable : el;
  return v is FieldElement && !v.isStatic && v.isFinal && !v.isLate && !v.isAbstract && !v.isExternal ? v : null;
}

/// The identity of a class across analysis contexts: `-C` at the parent of several packages makes one context for each,
/// and the element of the same class in two of them is two objects (`==` is false), so a class is compared by its
/// library URI and its name (the same as the type IDs of the stream).
String classKey(InterfaceElement e) => typeId(e.thisType);

class MethodImpl {
  MethodImpl(this.cls, this.id, [this.el]);
  final InterfaceElement cls;
  final String id;
  /// The member itself, for [Program.dynamicCandidates] to read its parameters.
  final ExecutableElement? el;
}

bool isMethodMember(Element el) => el is MethodElement;

/// A getter or a setter that is code of its own: not the one that a field makes, which a `field_load` (`field_store`) of the name reads.
bool accessor(Element el) => el is PropertyAccessorElement && !el.isOriginVariable;

/// The most accessors that a read or a write of a member of a `dynamic` value calls: the same as ir.ValueEnumerateMost,
/// the limit of the calls of a function value (the core refuses a smaller `uncalled`).
const maxDynamicAccessors = 32;

/// The texts, grouped as the stream has them: the same text for every
/// position it belongs to.
class Texts {
  /// Files of dependencies: the core wants no text of them.
  final Set<String> skip = {};
  final Map<String, Map<String, Map<String, Set<int>>>> byKind = {}; // kind -> file -> text -> offsets
  final Map<String, (String call, List<String> args)> calls = {}; // "file\u0000offset"
  final List<(String id, String body, String source)> funcs = [];

  void add(String kind, String file, String text, int offset) {
    if (text.isEmpty || skip.contains(file)) return;
    ((byKind[kind] ??= {})[file] ??= {})[text] ??= <int>{};
    byKind[kind]![file]![text]!.add(offset);
  }

  void write(StreamOut out) {
    for (final kind in ['cond', 'expr', 'snippet']) {
      final files = byKind[kind];
      if (files == null) continue;
      for (final file in files.keys.toList()..sort()) {
        final texts = files[file]!;
        for (final text in texts.keys.toList()..sort()) {
          out.text(kind, file, text, texts[text]!.toList()..sort());
        }
      }
    }
    final keys = calls.keys.toList()..sort();
    for (final k in keys) {
      final (call, args) = calls[k]!;
      final i = k.indexOf('\u0000');
      out.callText(k.substring(0, i), int.parse(k.substring(i + 1)), call, args);
    }
    for (final (id, body, source) in funcs) {
      out.funcText(id, body, source);
    }
  }
}

class Program {
  Program(this.root, this.out);
  final String root;
  final StreamOut out;
  /// For tests: a function whose id contains this fails, as one that cannot be lowered does.
  String? failIn;
  final texts = Texts();
  final funcTypes = FuncTypes(); // the types of the functions used as values, and of the called values
  final methods = <String, List<MethodImpl>>{}; // by member name
  final types = <String, Set<String>>{}; // a class -> the types it extends, implements, mixes in
  final typeFields = <String, List<(String, String, bool)>>{}; // a class -> the instance fields it declares (name, type, final and not late), in source order
  final classes = <InterfaceElement>{}; // every class, mixin and enum read, for the members that a class inherits
  /// The classes, mixins, enums and extension types declared in the files of the project itself (not of a dependency read).
  /// A dependency does not import the project, so none of its classes is a subtype of one of these: every override of a
  /// member of one of them is in a file that is read (the closed world that [singleRootCandidate] relies on).
  final rootClasses = <String>{}; // by [classKey]
  /// True when what was read speaks against the closed world of [singleRootCandidate]: a part file that is not there, a
  /// package_config.json that is not there or old, a dependency that was refused (dependency_not_allowed). The calls that
  /// are made direct on the assumption then say so (closed_world_doubt). Not set for the tests that were left out, or a
  /// package that was not asked for: nothing that was read says they subclass a class of the project.
  bool closedWorldDoubt = false;
  /// True when a file of the project has a compile or syntax error: a static type then does not say what the value is
  /// (a constructor or a function that does not resolve gives back what it was given, as the type it was written as).
  bool codeHasErrors = false;
  /// The instance fields that the code read declares, for [resolveOverriddenFields].
  final fieldsSeen = <FieldElement>[];

  /// The getters of the fields that a read of the field gets the value of (see [resolveOverriddenFields]).
  final storedGetters = <String>{};
  /// The ids of the getters and setters of a field that a read (a write) of the field calls, not `field_load`
  /// (`field_store`): see [resolveOverriddenFields].
  final overriddenAccessors = <String>{};

  /// The ids of the getters and setters of the fields with storage that are written as functions of their own.
  final fieldFunctions = <String>{};
  final boundDone = <String>{}; // the bound-method functions (a tear-off of an instance method) already written
  final overriddenEq = <String, bool>{}; // whether an SDK `==` is overridden by the program, by (operator, class): exprs.dart `_overriddenHere`
  final unitsByPath = <String, UnitInfo>{}; // the units read, by the full path of their file
  final bodies = <String>{}; // the symbols of what has a body here
  /// The names of the packages of --body-rowed.
  var rowed = const <String>{};
  /// The constructors that are written out: the ones that have something to do, and the ones that a
  /// constructor which has something to do calls (the implicit `super()` runs the field initializers
  /// of the base class, even when the base constructor itself is empty).
  final ctorsOut = <String>{};
  /// The files of the dependencies (not the project's code): a factory declared in one is not followed to what it redirects to,
  /// so that the models of the factory itself (the user's too) are the ones that apply.
  final depFiles = <String>{};
  final ctorCalls = <String, Set<String>>{}; // a constructor -> the constructors it calls
  /// The default constructors of classes that declare none, with the constructor of the superclass each one calls (the
  /// implicit `super()`), and the class that holds that constructor. When that class is read, both are written out even
  /// if nothing is in them: the call is a call that the source makes, and it must have a callee to go to.
  final implicitSuperCtors = <(String ctor, String superCtor, String superClass)>[];
  /// The variables of the library and the static fields whose initializer calls something: reading one
  /// runs the initializer, at a place that the reader does not say (see `_lazyInitCall`).
  final lazyInits = <String>{};
  /// The `late` instance fields with an initializer, by name: each has a function (`x$init`) that a read of it calls.
  final _lateFields = <String, List<MethodImpl>>{};

  /// The `late` fields whose initializer gives the same value whenever it runs (a literal, or a read of a field that is
  /// set once: [_setOnce]), with the field that it reads: the constructor runs it.
  final _sameAlways = <FieldElement, FieldElement?>{};

  void noteLateField(FieldElement fe, Expression init) {
    var e = init;
    if (e is PropertyAccess && e.target is ThisExpression) e = e.propertyName;
    final read = e is SimpleIdentifier ? _setOnce(e.element) : null;
    final literal = e is BooleanLiteral || e is IntegerLiteral || e is DoubleLiteral || e is NullLiteral || e is SimpleStringLiteral || e is ListLiteral && e.elements.isEmpty || e is SetOrMapLiteral && e.elements.isEmpty;
    // (a mixin's fields are run by a constructor of another class, which may be in another file: they stay functions)
    if (fe.enclosingElement is ClassElement && (literal || read != null)) _sameAlways[fe] = read;
    final cls = fe.enclosingElement;
    final g = fe.getter;
    if (cls is InterfaceElement && g != null) (_lateFields[fe.name ?? ''] ??= []).add(MethodImpl(cls, '${symbolOf(fe)}\$init', g));
  }

  /// The id of the function of the initializer of [fe], null when it is no `late` field with one that was read.
  String? lateInit(FieldElement fe) {
    if (fe.isStatic || !fe.isLate || runByConstructor(fe)) return null;
    final id = '${symbolOf(fe)}\$init';
    return (_lateFields[fe.name ?? ''] ?? const []).any((m) => m.id == id) ? id : null;
  }

  bool runByConstructor(FieldElement fe) {
    if (!_sameAlways.containsKey(fe)) return false;
    final g = _sameAlways[fe]?.getter;
    // a subclass that overrides the field that is read makes it a call
    return g == null || !overriddenAccessors.contains(funcId(g));
  }

  /// The ones that a read of `d.name` of a `dynamic` value may run (the receivers as for [dynamicCandidates]).
  List<MethodImpl> lateInitCandidates(String name, LibraryElement? from, Set<InterfaceElement>? receivers) => [
        for (final impl in _lateFields[name] ?? const <MethodImpl>[])
          if (!runByConstructor((impl.el as PropertyAccessorElement).variable as FieldElement) && (!name.startsWith('_') || impl.el?.library == from) && (receivers == null || receivers.any((r) => _reaches(r, impl, name)))) impl,
      ]..sort((a, b) => a.id.compareTo(b.id));

  /// Closes [ctorsOut] over [ctorCalls]: a constructor that calls one that is written out is written out.
  void closeCtors() {
    if (implicitSuperCtors.isNotEmpty) {
      final read = {for (final c in classes) classKey(c)};
      for (final (ctor, sup, cls) in implicitSuperCtors) {
        if (!read.contains(cls)) continue;
        ctorsOut.add(ctor);
        ctorsOut.add(sup);
      }
    }
    var changed = true;
    while (changed) {
      changed = false;
      for (final e in ctorCalls.entries) {
        if (!ctorsOut.contains(e.key) && e.value.any(ctorsOut.contains)) {
          ctorsOut.add(e.key);
          changed = true;
        }
      }
    }
  }
  final globals = <String, (String type, Pos pos)>{};
  var maxSourceLines = 80;

  void noteGlobal(String name, String type, Pos pos) => globals.putIfAbsent(name, () => (type, pos));

  // What [candidates] reads, kept until [classes] or [bodies] (and so [methods], which only grows when [bodies] does: [_noteBody] adds to it only for a body it added) change:
  // a call site asks it several times, and each ask used to walk every class and compare keys of strings.
  int _candSig = -1;
  final _candMemo = <String, List<String>>{};
  final _inheritMemo = <String, Map<String, String>>{};
  final _selfAndSupers = <InterfaceElement, Set<String>>{}; // a class -> its own [classKey] and those of its supertypes
  Map<String, List<InterfaceElement>>? _subtypesByKey; // a [classKey] -> the classes read that are it or a subtype of it

  void _candValidate() {
    final sig = classes.length * 1000003 + bodies.length;
    if (sig == _candSig) return;
    _candSig = sig;
    _candMemo.clear();
    _inheritMemo.clear();
    _selfAndSupers.clear();
    _subtypesByKey = null;
  }

  Map<String, List<InterfaceElement>> _subtypes() => _subtypesByKey ??= () {
        final r = <String, List<InterfaceElement>>{};
        for (final c in classes) {
          for (final k in _keysOf(c)) {
            (r[k] ??= []).add(c);
          }
        }
        return r;
      }();

  /// Reports whether an extension type that is read is a subtype of [cls].
  bool hasExtensionSubtype(InterfaceElement cls) =>
      (_subtypes()[classKey(cls)] ?? const <InterfaceElement>[]).any((c) => c is ExtensionTypeElement);

  /// Reports whether a class that is read is a subtype of [cls].
  bool hasSubtype(InterfaceElement cls) => (_subtypes()[classKey(cls)] ?? const <InterfaceElement>[]).any((c) => c != cls);

  Set<String> _keysOf(InterfaceElement c) =>
      _selfAndSupers[c] ??= {classKey(c), for (final s in c.allSupertypes) classKey(s.element)};

  /// The functions a call to the method may reach, among the code here: the
  /// method itself and what overrides it (class hierarchy analysis).
  List<String> candidates(ExecutableElement m, InterfaceElement? receiver) {
    _candValidate();
    final base = m.baseElement;
    final self = funcId(base);
    final start = receiver ?? base.enclosingElement;
    final startKey = start is InterfaceElement ? classKey(start) : null;
    return _candMemo['$self\u0000$startKey'] ??= List.unmodifiable(_candidates(base, self, start, startKey));
  }

  List<String> _candidates(ExecutableElement base, String self, Element? start, String? startKey) {
    final out = <String>{};
    if (bodies.contains(self)) out.add(self);
    final name = memberKey(base);
    final impls = methods[name] ?? const <MethodImpl>[];
    if (startKey != null) {
      for (final impl in impls) {
        if (_keysOf(impl.cls).contains(startKey)) out.add(impl.id);
      }
    }
    // A class that declares no such method and takes it from a mixin or a superclass: it is a subtype of the
    // receiver's type, and the method it runs is the inherited one (the mixin does not have to be a subtype of it).
    if (start is InterfaceElement && impls.isNotEmpty) {
      final index = _subtypes();
      for (final c in index[startKey] ?? const <InterfaceElement>[]) {
        final id = inherited(c, name);
        if (id != null) out.add(id);
      }
    }
    return out.toList()..sort();
  }

  /// The functions that `d.m(x)` of a `dynamic` receiver may reach: every instance method named [name] with a body, in
  /// any class that is read, that takes the arguments of the call ([positional] of them, and the names [named] of the named
  /// ones). Nothing says which class the receiver is, so the name is all there is to go by (a method of another class with the
  /// same name is a candidate too: that is the price of finding the one that is called). A private name is only reached from its own
  /// library ([from]; when the caller's library is not known, a private name has no candidate; a resolved unit always has one, so no fixed case reaches that: it is only a guard). When the classes that the receiver was before it became `dynamic` are known ([receivers]: dynamicReceiverClasses),
  /// only the methods of those classes, of their supertypes and of their subtypes are candidates.
  ///
  /// The arguments of the call are laid out as for a callee (the positional ones, then the named ones by name: [_arguments]), so
  /// a candidate that could not take them is left out: one that has more positional parameters than the
  /// call has arguments when it passes a named one, and one that has no named parameter of a name that is passed (the ones it has
  /// and the call does not pass are nil: the caller lays each candidate's named parameters out by name).
  ///
  /// [member] says which kind of member is asked for: a method (the default), or for a read or a write of `d.x` a getter or a
  /// setter that is written ([accessor]); a setter's name ends in "=" ([memberKey]).
  List<MethodImpl> dynamicCandidates(String name, int positional, List<String> named, LibraryElement? from,
      [Set<InterfaceElement>? receivers, bool Function(Element) member = isMethodMember]) {
    final sorted = [...named]..sort();
    final out = <MethodImpl>[];
    for (final impl in methods[name] ?? const <MethodImpl>[]) {
      final el = impl.el;
      if (el == null || !member(el) || el.isStatic || !bodies.contains(impl.id)) continue;
      if (name.startsWith('_') && el.library != from) continue;
      if (receivers != null && !receivers.any((r) => _reaches(r, impl, name))) continue;
      final params = orderedParams(el);
      final pos = params.where((p) => !p.isNamed).toList();
      final nam = params.where((p) => p.isNamed).map((p) => p.name ?? '').toList();
      if (positional > pos.length || positional < pos.where((p) => p.isRequiredPositional).length) continue;
      if (sorted.isNotEmpty) {
        if (positional != pos.length || !sorted.every(nam.contains)) continue;
      }
      // a required named parameter that the call does not pass is a call that cannot be made
      final req = params.where((p) => p.isRequiredNamed).map((p) => p.name ?? '');
      if (req.any((r) => !sorted.contains(r))) continue;
      out.add(impl);
    }
    return out..sort((a, b) => a.id.compareTo(b.id));
  }

  /// The classes that an object can be made of that run one of [candidates] for the member [name] without declaring it:
  /// each with the one it runs (ir.Callee.Inherit). What a class runs is read from the elements, not from the bodies that
  /// were read: a class whose member is one that is not among [candidates] (the SDK's, a dependency's), or that has none,
  /// is left out, so that nothing is said of it.
  Map<String, String> inheritedCandidates(List<String> candidates, String name, LibraryElement? library) {
    _candValidate();
    // one candidate: there is nothing to tell apart
    if (candidates.length < 2) return const {};
    // only a private name depends on the library it is called in
    final key = [name, if (name.startsWith('_')) '${library?.uri}', ...candidates].join('\u0000');
    return _inheritMemo[key] ??= _inherited(candidates.toSet(), name, library);
  }

  Map<String, String> _inherited(Set<String> candidates, String name, LibraryElement? library) {
    final out = <String, String>{};
    for (final c in classes) {
      if (c is! EnumElement && (c is! ClassElement || c.isAbstract)) continue;
      final m = _runs(c, name, library);
      if (m == null || m.enclosingElement == c) continue;
      final id = funcId(m.baseElement);
      if (candidates.contains(id)) out[classKey(c)] = id;
    }
    return out;
  }

  /// The method that an object of the class [cls] runs for [name] as it is called in [library]: the first one declared
  /// in [_lookupOrder]. Not [inherited], which sees only the bodies that were read and goes past a member that has none
  /// (an SDK mixin's over a class of the project): here the walk ends at that member, which is the one that runs. A
  /// private name of another library is another member, which overrides nothing.
  MethodElement? _runs(InterfaceElement cls, String name, LibraryElement? library) {
    for (final c in _lookupOrder(cls)) {
      final m = c.getMethod(name);
      if (m != null && !m.isAbstract && !m.isStatic && (!name.startsWith('_') || m.library == library)) return m;
    }
    return null;
  }

  // Whether a value of class [r] (or of a subtype of it) may run [impl]: it is declared in r, in a supertype of r (inherited), in a
  // subtype of r (an override), or in a class that a subtype of r takes it from without declaring it itself (a mixin or a
  // superclass that is not a subtype of r: the same rule as [_candidates]).
  bool _reaches(InterfaceElement r, MethodImpl impl, String name) {
    _candValidate();
    final rk = classKey(r);
    if (_keysOf(impl.cls).contains(rk) || _keysOf(r).contains(classKey(impl.cls))) return true;
    for (final c in _subtypes()[rk] ?? const <InterfaceElement>[]) {
      if (inherited(c, name) == impl.id) return true;
    }
    return false;
  }

  /// The functions that `super.m()` (or `super.x`, `super.x = v`, `super + o`, `super[i]`) written in the mixin [mixin]
  /// may reach: in each class that applies the mixin (`with`, or `class C = A with M;`), the member that comes next in the
  /// order of the application: the mixins applied before it (the last one first), then the superclass's. Empty when no
  /// class that is read applies the mixin (the caller keeps the member of the `on` type then).
  ///
  /// [unresolved] is true when some application has no next member that is read (the superclass is the SDK's or a dependency
  /// that was not read, so [inherited] finds nothing): the callee is then not certain, whatever the others say. The member
  /// of the `on` type (the one [m] names) is kept among the candidates in that case.
  ({List<String> ids, bool unresolved}) superCandidates(InterfaceElement mixin, ExecutableElement m) {
    final name = memberKey(m.baseElement);
    final key = classKey(mixin);
    final out = <String>{};
    var unresolved = false;
    for (final c in classes) {
      final i = c.mixins.indexWhere((t) => classKey(t.element) == key);
      if (i < 0) continue;
      String? id;
      for (var j = i - 1; j >= 0 && id == null; j--) {
        id = _ownImpl(c.mixins[j].element, name);
      }
      if (id == null) {
        final sup = c.supertype?.element;
        if (sup != null) id = inherited(sup, name);
      }
      if (id != null) {
        out.add(id);
      } else {
        unresolved = true;
      }
    }
    if (unresolved && out.isNotEmpty) {
      final own = funcId(m.baseElement);
      if (bodies.contains(own)) out.add(own);
    }
    return (ids: out.toList()..sort(), unresolved: unresolved);
  }

  /// The body that the class or mixin [e] declares for the member [name] itself (not what it inherits).
  String? _ownImpl(InterfaceElement e, String name) {
    final key = classKey(e);
    for (final impl in methods[name] ?? const <MethodImpl>[]) {
      if (classKey(impl.cls) == key) return impl.id;
    }
    return null;
  }

  /// The one function that a call of the instance member [m] reaches, when that is certain enough to call it directly:
  /// the member is declared by a class of the project (not a dependency's), and there is exactly one candidate, which
  /// has a body here. The assumption is a closed world: the code that is read holds every subclass of a class of the
  /// project, since a dependency cannot import the project. (Code that is not read, such as the tests when they are
  /// left out, could still subclass it; that is the assumption.) Null otherwise: the call stays dynamic.
  ///
  /// [cls] is the receiver's class (the static type of the receiver, which may be a subtype of the class that declares
  /// [m]). Both it and the class that declares [m] must be the project's: a method that the SDK or a dependency declares
  /// (`Object.toString` on `class Mine {}`) has a body that is not read, so one candidate here is not the one callee.
  String? singleRootCandidate(ExecutableElement m, InterfaceElement cls) {
    if (!rootClasses.contains(classKey(cls))) return null;
    final decl = m.baseElement.enclosingElement;
    if (decl is! InterfaceElement || !rootClasses.contains(classKey(decl))) return null;
    final c = candidates(m, cls);
    if (c.length != 1 || !bodies.contains(c.single)) return null;
    if (_hasBodilessNoSuchMethod(m, cls)) return null;
    return c.single;
  }

  /// Reports whether what `toString` returns is all that a value of the static type [cls] puts into a string. Every
  /// class that the value may be has to be the project's (the closed world of [singleRootCandidate]), and every
  /// `toString` in its chain of inheritance has to be `Object`'s (which prints no field) or a body of the project that
  /// is read (the whole chain: `super.toString()` runs the next one). Not for an enum (it prints its name, which no
  /// body here says), an extension type (the value is the one it wraps), or a class that nothing read makes a value of.
  /// `noSuchMethod` never answers `toString`: every class has `Object`'s. Nothing is sure in code with errors.
  bool printsOnlyToString(InterfaceElement cls) {
    if (closedWorldDoubt || codeHasErrors || !rootClasses.contains(classKey(cls))) return false;
    _candValidate();
    var concrete = false;
    for (final c in _subtypes()[classKey(cls)] ?? const <InterfaceElement>[]) {
      if (c is EnumElement) return false;
      if (c is! ClassElement || c.isAbstract) continue;
      concrete = true;
      for (final k in _inheritanceChain(c)) {
        final m = k.getMethod('toString');
        if (m == null || m.isAbstract || (k is ClassElement && k.isDartCoreObject)) continue;
        if (!rootClasses.contains(classKey(k)) || !bodies.contains(funcId(m.baseElement))) return false;
      }
    }
    return concrete;
  }

  /// A class that is a subtype of [cls], has a `noSuchMethod` of its own (it, or a class or mixin in its chain of
  /// inheritance (superclasses and mixins; not an interface it only implements) declares one: not Object's) and no
  /// body for the member: its instances answer the call by `noSuchMethod`, so the call may reach something that is
  /// not a candidate. (`class Fake implements Root { noSuchMethod(...) }`.)
  bool _hasBodilessNoSuchMethod(ExecutableElement m, InterfaceElement cls) {
    final name = memberKey(m.baseElement);
    final key = classKey(cls);
    for (final c in classes) {
      if (classKey(c) != key && !c.allSupertypes.any((s) => classKey(s.element) == key)) continue;
      if (!_inheritanceChain(c).any((e) => e.getMethod('noSuchMethod') != null && !(e is ClassElement && e.isDartCoreObject))) continue;
      if (inherited(c, name) == null) return true;
    }
    return false;
  }
}

extension FieldOverrides on Program {
  /// After every class is read: decides which getters (setters) of fields are functions, and which reads (writes) of a
  /// field are calls.
  ///
  /// The getter (setter) that a field with storage makes is a function of its own (reading or writing the field of
  /// `this`) and a candidate of the calls of that member when a subclass overrides it with an explicit getter (setter),
  /// or when it implements a member that is not storage ([_declaresCall]) for its class or for a class that takes the
  /// field from it (`extends`, `with`). Only an overridden one is also read (written) by a call through the class of the
  /// field; a field that nothing overrides is left as it is: `field_load` and `field_store`.
  ///
  /// An `abstract` field has no storage: a read (a write) of it is a call of what implements it. When nothing read
  /// implements it, it stays `field_load` (`field_store`), so that a value stored in it is still read back.
  ///
  /// The same closed world as [singleRootCandidate]: a subclass that is not read (a test left out) is not seen.
  ///
  /// It also lists the fields that a `field_load` surely reads ([storedGetters]): declared in a class that was read, not
  /// `abstract` or `external` (what implements one may be a getter), and in a class none of whose subtypes answers the
  /// member by `noSuchMethod`.
  void resolveOverriddenFields() {
    _candValidate();
    final abstractFields = <FieldElement>[];
    for (final fe in fieldsSeen) {
      final cls = fe.enclosingElement;
      final name = fe.name;
      if (cls is! InterfaceElement || name == null || fe.isStatic || !(fe.isOriginDeclaration || fe.isOriginDeclaringFormalParameter) || fe.isExternal) continue;
      if (fe.isAbstract) {
        abstractFields.add(fe);
        continue;
      }
      final key = classKey(cls);
      var getter = false;
      var setter = false;
      var implementsGetter = false;
      var implementsSetter = false;
      final private = name.startsWith('_');
      for (final c in _subtypes()[key] ?? const <InterfaceElement>[]) {
        if (_inheritanceChain(c).any((e) => classKey(e) == key)) {
          implementsGetter |= _declaresCall(c, cls, name, (t) => t.getGetter(name));
          implementsSetter |= _declaresCall(c, cls, name, (t) => t.getSetter(name));
        }
        if (classKey(c) == key) continue;
        // what the class declares, and what the mixins it applies declare (a mixin need not be `on` the class)
        for (final d in [c, for (final m in c.mixins) m.element]) {
          // a private name is another one in another library
          if (private && d.library != cls.library) continue;
          final g = d.getGetter(name);
          if (g != null && g.isOriginDeclaration && !g.isOriginVariable && !g.isAbstract) getter = true;
          final s = d.getSetter(name);
          if (s != null && s.isOriginDeclaration && !s.isOriginVariable && !s.isAbstract) setter = true;
        }
      }
      for (final (a, over, impl) in [(fe.getter, getter, implementsGetter), (fe.setter, setter, implementsSetter)]) {
        // `fe.setter` is the explicit `set name` when a final field and a setter share a name: that one has a body of
        // its own and is lowered as a method, so only an accessor that the field itself makes (isOriginVariable) is made.
        if (a == null || !(over || impl) || !a.isOriginVariable) continue;
        final id = funcId(a);
        fieldFunctions.add(id);
        if (over) overriddenAccessors.add(id);
        if (bodies.add(id)) (methods[memberKey(a)] ??= []).add(MethodImpl(cls, id, a));
      }
    }
    // after every accessor of a field with storage is noted: a class with `noSuchMethod` may have no other body for a member
    for (final fe in fieldsSeen) {
      final cls = fe.enclosingElement;
      final g = fe.getter;
      if (cls is InterfaceElement && g != null && !fe.isAbstract && !fe.isExternal && !_hasBodilessNoSuchMethod(g, cls)) {
        storedGetters.add(funcId(g));
      }
    }
    // after the fields with storage, which are among what implements an abstract one
    for (final fe in abstractFields) {
      for (final a in [fe.getter, fe.setter]) {
        if (a != null && candidates(a, fe.enclosingElement as InterfaceElement).isNotEmpty) overriddenAccessors.add(funcId(a));
      }
    }
  }

  /// Whether [c] or a supertype of it declares the accessor that [member] gets as something that is not storage (`int get n;`,
  /// a getter with a body, an `abstract` field): a field of [owner] that [c] takes is then an implementation of it, and a
  /// call through the supertype may reach the field. A field that only shadows another field is read by its name already.
  bool _declaresCall(InterfaceElement c, InterfaceElement owner, String name, PropertyAccessorElement? Function(InterfaceElement) member) {
    // [c] itself too: it may declare again, as `abstract`, a field with storage that it inherits
    for (final e in [c, for (final t in c.allSupertypes) t.element]) {
      if (e.library.uri.scheme == 'dart') continue;
      // a private name is another one in another library
      if (name.startsWith('_') && e.library != owner.library) continue;
      final a = member(e);
      if (a != null && (!a.isOriginVariable || a.isAbstract)) return true;
    }
    return false;
  }

  /// The accessors of [fe] that are written as functions (see [resolveOverriddenFields]).
  List<ExecutableElement> fieldFunctionsOf(FieldElement fe) => [
        for (final a in [fe.getter, fe.setter])
          if (a != null && fieldFunctions.contains(funcId(a))) a,
      ];
}

extension on Program {
  /// [cls], the mixins it applies and, in turn, its superclass's: what an instance takes its members from (not the interfaces
  /// it only implements, and not the `on` types of a mixin).
  List<InterfaceElement> _inheritanceChain(InterfaceElement cls) {
    final out = <InterfaceElement>[];
    for (InterfaceElement? c = cls; c != null && !out.contains(c); c = c.supertype?.element) {
      out.add(c);
      for (final m in c.mixins) {
        if (!out.contains(m.element)) out.add(m.element);
      }
    }
    return out;
  }

  /// The body that an instance of [cls] runs for the member [name], among the bodies that were read: the first one in
  /// [_lookupOrder].
  String? inherited(InterfaceElement cls, String name) {
    for (final c in _lookupOrder(cls)) {
      final id = _ownImpl(c, name);
      if (id != null) return id;
    }
    return null;
  }
}

/// Where an instance of [cls] takes a member from, in the order it is looked up: the class's own, else the mixins' (the
/// last one first), else the superclass's. An interface that the class only implements gives none.
Iterable<InterfaceElement> _lookupOrder(InterfaceElement cls) sync* {
  final seen = <InterfaceElement>{};
  for (InterfaceElement? c = cls; c != null && seen.add(c); c = c.supertype?.element) {
    yield c;
    for (final m in c.mixins.reversed) {
      yield m.element;
    }
  }
}

/// A unit being lowered: its syntax, and the conversion of positions.
class UnitInfo {
  UnitInfo(this.prog, this.file, this.unit, this.source, this.lines, {this.dep = false}) {
    if (dep) prog.texts.skip.add(file);
    final path = unit.declaredFragment?.source.fullName;
    if (path != null) prog.unitsByPath[path] = this;
  }
  final bool dep; // a file of a dependency: read so that calls into it are followed
  final Program prog;
  final String file; // relative to the root
  final CompilationUnit unit;
  final String source;
  final LineInfo lines;

  Pos at(int offset) {
    final loc = lines.getLocation(offset);
    return Pos(file, offset, loc.lineNumber, loc.columnNumber);
  }

  /// The position of a node, and the texts the core will want for it.
  Pos pos(AstNode n, int offset) {
    final p = at(offset);
    final s = snippetOf(n);
    prog.texts.add('snippet', file, s, offset);
    prog.texts.add('cond', file, condOf(n), offset);
    return p;
  }

  /// A call: its position is the opening parenthesis, and the core also gets
  /// the normalized expression and the text of the call and of its arguments.
  Pos callPos(AstNode call, ArgumentList args, List<AstNode?> slots) {
    final off = args.leftParenthesis.offset;
    final p = pos(call, off);
    prog.texts.add('expr', file, normalized(call.beginToken, call.endToken), off);
    if (!prog.texts.skip.contains(file)) prog.texts.calls['$file\u0000$off'] = (
      raw(call),
      [for (final s in slots) s == null ? '' : raw(s)],
    );
    return p;
  }

  /// The position of a place where a field is read or written.
  Pos fieldPos(AstNode n, int offset) {
    final p = pos(n, offset);
    prog.texts.add('expr', file, normalized(statementOf(n).beginToken, statementOf(n).endToken), offset);
    return p;
  }

  String raw(AstNode n) => source.substring(n.offset, n.end);

  AstNode statementOf(AstNode n) {
    for (AstNode? x = n; x != null; x = x.parent) {
      if (x is Statement && x is! Block) return x;
      if (x is FieldDeclaration || x is TopLevelVariableDeclaration || x is Declaration && x is! VariableDeclaration && x is! FormalParameter) {
        return x;
      }
    }
    return n;
  }

  /// The statement around the node, as a reader wants it: the header of a
  /// compound statement, the whole of a simple one.
  String snippetOf(AstNode n) {
    for (AstNode? x = n; x != null; x = x.parent) {
      int? end;
      switch (x) {
        case IfStatement():
          end = x.rightParenthesis.end;
        case WhileStatement():
          end = x.rightParenthesis.end;
        case ForStatement():
          end = x.rightParenthesis.end;
        case SwitchStatement():
          end = x.rightParenthesis.end;
        case TryStatement():
          end = x.body.offset;
        case DoStatement():
          end = x.body.offset;
        case Block():
        case SwitchMember():
        case CatchClause():
          continue;
        case Statement():
          end = x.end;
        case FunctionDeclaration():
          end = x.functionExpression.body.offset;
        case MethodDeclaration():
          end = x.body.offset;
        case ConstructorDeclaration():
          end = x.body.offset;
        case FieldDeclaration():
          end = x.end;
        case TopLevelVariableDeclaration():
          end = x.end;
        // default-ok: only the text that is shown: the walk goes up to the next node that has a text
        default:
          continue;
      }
      return _dedent(source.substring(x.offset, end).trimRight());
    }
    return '';
  }

  String _dedent(String s) => s;

  /// The condition of the if, the loop or the conditional expression the node
  /// is in.
  String condOf(AstNode n) {
    for (AstNode? x = n; x != null; x = x.parent) {
      switch (x) {
        case IfStatement():
          return raw(x.expression);
        case WhileStatement():
          return raw(x.condition);
        case DoStatement():
          return raw(x.condition);
        case ForStatement():
          final p = x.forLoopParts;
          if (p is ForParts && p.condition != null) return raw(p.condition!);
        case ConditionalExpression():
          return raw(x.condition);
        // default-ok: only the text that is shown: a node that is not a condition has none
        default:
      }
    }
    return '';
  }

  /// The tokens from [from] to [to], without comments, joined by spaces.
  String normalized(Token from, Token to) {
    final b = StringBuffer();
    for (Token? t = from; t != null; t = t.next) {
      if (b.isNotEmpty) b.write(' ');
      b.write(t.lexeme);
      if (t == to || t.type == TokenType.EOF) break;
    }
    return b.toString();
  }

  String bodyText(AstNode n) => normalized(n.beginToken, n.endToken);

  String sourceText(AstNode n) {
    final lines = raw(n).split('\n');
    if (lines.length > prog.maxSourceLines) {
      return [...lines.take(prog.maxSourceLines), '// ... (cut)'].join('\n');
    }
    return lines.join('\n');
  }

  void funcTexts(String id, AstNode n) => prog.texts.skip.contains(file) ? null : prog.texts.funcs.add((id, bodyText(n), sourceText(n)));
}
