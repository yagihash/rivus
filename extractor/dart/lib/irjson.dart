// The neutral IR as the Go side reads it (internal/ir: JSON Lines,
// "rivus.ir/16"). Only what the extractor writes is here.
import 'dart:convert';

const schemaVersion = 'rivus.ir/16';

/// A position: a range in a file. The offset counts UTF-16 code units, the
/// way Dart counts; the core only compares offsets of the same file.
class Pos {
  const Pos(this.file, this.offset, this.line, this.col);
  static const none = Pos('', 0, 0, 0);
  final String file;
  final int offset;
  final int line;
  final int col;

  bool get isNone => file.isEmpty;

  Map<String, Object?> toJson() => isNone ? {} : {'file': file, 'offset': offset, 'line': line, 'col': col};
}

class Local {
  Local(this.name, this.type, this.cls);
  final String name;
  final String type;
  final String cls;

  Map<String, Object?> toJson() => {
        if (name.isNotEmpty) 'name': name,
        if (type.isNotEmpty) 'type': type,
        if (cls.isNotEmpty) 'class': cls,
      };
}

class Param {
  Param(this.name, this.type, this.cls, this.display, {this.captured = false});
  final String name;
  final String type;
  final String cls;
  final String display;
  final bool captured;

  Map<String, Object?> toJson() => {
        if (name.isNotEmpty) 'name': name,
        if (type.isNotEmpty) 'type': type,
        if (cls.isNotEmpty) 'class': cls,
        if (display.isNotEmpty) 'display': display,
        if (captured) 'captured': true,
      };
}

/// An instruction, as the map the stream has. Keys left out are the defaults.
typedef Instr = Map<String, Object?>;

class Edge {
  Edge(this.to, this.kind);
  final int to;
  final String kind;

  Map<String, Object?> toJson() => {'to': to, 'kind': kind};
}

class Blk {
  Blk(this.id);
  final int id;
  final List<Instr> instrs = [];
  Map<String, Object?>? term;
  final List<Edge> succs = [];

  Map<String, Object?> toJson() => {
        'id': id,
        if (instrs.isNotEmpty) 'instrs': instrs,
        'term': term ?? {'kind': 'unreachable'},
        if (succs.isNotEmpty) 'succs': succs.map((e) => e.toJson()).toList(),
      };
}

class FuncOut {
  FuncOut(this.id);
  final String id;
  String symbol = '';
  bool recv = false;
  bool exported = false;
  bool dep = false; // a function of a dependency
  bool entry = false; // where the program starts: main
  bool init = false; // the initializer of a variable: an entry, but not where a program starts
  List<String> overrides = const []; // the methods of the supertypes (outside dart:*) that this one overrides
  Pos pos = Pos.none;
  Pos end = Pos.none; // just past the source of the function; none for one that was made here
  final List<Param> params = [];
  final List<String> results = [];
  final List<Local> locals = [];
  final List<Blk> blocks = [];

  Map<String, Object?> toJson() => {
        'id': id,
        if (params.isNotEmpty) 'params': params.map((p) => p.toJson()).toList(),
        if (results.isNotEmpty) 'results': results,
        if (locals.isNotEmpty) 'locals': locals.map((l) => l.toJson()).toList(),
        'blocks': blocks.map((b) => b.toJson()).toList(),
        'roots': [0],
        if (!pos.isNone) 'pos': pos.toJson(),
        if (!end.isNone) 'end': end.toJson(),
        if (exported) 'exported': true,
        if (dep) 'dep': true,
        if (entry) 'entry': true,
        if (init) 'init': true,
        if (symbol.isNotEmpty) 'symbol': symbol,
        if (recv) 'recv': true,
        if (overrides.isNotEmpty) 'overrides': overrides,
      };
}

/// Writes the stream.
class StreamOut {
  StreamOut(this.sink) {
    _line({'schema_version': schemaVersion});
  }
  final StringSink sink;

  void _line(Object? o) => sink.writeln(jsonEncode(o));

  /// How many functions were written.
  int funcCount = 0;

  void func(FuncOut f) {
    funcCount++;
    _line({'kind': 'func', 'func': f.toJson()});
  }
  void global(String name, String type, Pos pos) =>
      _line({'kind': 'global', 'global': {'name': name, if (type.isNotEmpty) 'type': type, if (!pos.isNone) 'pos': pos.toJson()}});
  void type(String id, List<String> supers, [List<(String, String, bool)> fields = const []]) => _line({
        'kind': 'type',
        'type': {
          'id': id,
          if (supers.isNotEmpty) 'supers': supers,
          if (fields.isNotEmpty) 'fields': [for (final f in fields) {'name': f.$1, if (f.$2.isNotEmpty) 'type': f.$2, if (f.$3) 'final': true}],
        },
      });
  /// [name] is another name of [target] (the record of the Rust and Go extractors): a library that exports what another declares.
  void typeAlias(String name, String target) => _line({'kind': 'type_alias', 'type_alias': {'name': name, 'target': target}});
  /// A type of functions used as values: the functions, and the static types of called values that it is not a subtype of.
  void funcType(String id, List<String> funcs, List<String> notSubtypeOf) =>
      _line({'kind': 'func_type', 'func_type': {'id': id, 'funcs': funcs, 'not_subtype_of': notSubtypeOf}});
  void implementations(String method, List<String> impls) =>
      _line({'kind': 'implementations', 'implementations': {'method': method, 'impls': impls}});
  void text(String kind, String file, String text, List<int> offsets) =>
      _line({'kind': 'text', 'text': {'kind': kind, 'file': file, 'text': text, 'offsets': offsets}});
  void callText(String file, int offset, String call, List<String> args) => _line({
        'kind': 'call_text',
        'call_text': {'file': file, 'offset': offset, if (call.isNotEmpty) 'call': call, if (args.isNotEmpty) 'args': args}
      });
  void funcText(String id, String body, String source) => _line({
        'kind': 'func_text',
        'func_text': {'func': id, if (body.isNotEmpty) 'body': body, if (source.isNotEmpty) 'source': source}
      });
  void testsSkipped(int files, int devDependencies, List<String> names, List<String> notes,
          {int skippedDirs = 0, List<String> skippedDirNames = const []}) =>
      _line({
        'kind': 'tests_skipped',
        'tests_skipped': {
          'files': files,
          'dev_dependencies': devDependencies,
          if (names.isNotEmpty) 'dev_dependency_names': names,
          if (notes.isNotEmpty) 'notes': notes,
          if (skippedDirs > 0) 'skipped_dirs': skippedDirs,
          if (skippedDirNames.isNotEmpty) 'skipped_dir_names': skippedDirNames
        }
      });
  /// A dependency that was left out by --own-packages-only.
  void depNotRead(String unit) => _line({'kind': 'dep_not_read', 'dep_not_read': unit});

  /// The functions of a package that were left without a body because the models stand for it (--body-replaced).
  void bodyNotRead(String unit, int functions) => _line({
        'kind': 'body_not_read',
        'body_not_read': {'unit': unit, 'functions': functions}
      });
  /// A function whose body the extractor could not read (the same record as the Rust extractor's): the core follows a call of it as a
  /// call to a function with no body, and says that the body was there. [unit] is `package:name` (or the file), [why] is one line.
  void fnSkipped(String unit, String func, String why, {bool dependency = false}) => _line({
        'kind': 'fn_skipped',
        'fn_skipped': {'unit': unit, 'func': func, if (dependency) 'dependency': true, 'why': why}
      });
  /// [unread]: the file is in the result on a tree that is not what its text says (the core lists it in summary.unread).
  /// [func]: the function that holds what the message says (the findings that go through it carry the message).
  void loadError(String package, String message, {bool unread = false, String? func}) => _line(
      {'kind': 'load_error', 'load_error': {'package': package, 'message': message, if (unread) 'unread': true, if (func != null) 'func': func}});
}
