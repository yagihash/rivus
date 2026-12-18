// The names that a library shows by `export`.
//
// A package shows its API by a library of its own (`package:lib1/lib1.dart` with `export 'src/req.dart';`), and the program names what it
// uses where it is declared (`package:lib1/src/req.dart#Req`). A rule written for the library people import names the first; the stream
// says so with a `type_alias` record (public name -> declared name), as the Rust extractor does for `pub use`, and the core reads the
// rules through them. The names are the ones of `exportNamespace`, so `show`, `hide` and exports of exports are applied as the compiler
// applies them.
import 'package:analyzer/dart/element/element.dart';

import 'irjson.dart';
import 'names.dart';

/// Writes one `type_alias` for each name that a library of [libs] exports from another library. The libraries of the SDK are not
/// asked, and what is declared there is not named (a rule for the SDK is written for the library people import: [libraryUri]).
void writeExportAliases(StreamOut out, Iterable<LibraryElement> libs) {
  final byUri = <String, LibraryElement>{};
  for (final lib in libs) {
    if (lib.uri.scheme == 'dart') continue;
    byUri.putIfAbsent(libraryUri(lib), () => lib);
  }
  final aliases = <String, String>{};
  for (final entry in byUri.entries) {
    final from = entry.key;
    for (final e in entry.value.exportNamespace.definedNames2.entries) {
      final el = e.value;
      // a setter is named `x=` by the namespace: the rules name the variable
      if (e.key.endsWith('=')) continue;
      final name = el.name;
      if (el.library == null || name == null || name.isEmpty) continue;
      final declaredIn = libraryUri(el);
      if (declaredIn == from || declaredIn.startsWith('dart:')) continue;
      aliases['$from#${e.key}'] = '$declaredIn#$name';
    }
  }
  for (final k in aliases.keys.toList()..sort()) {
    out.typeAlias(k, aliases[k]!);
  }
}
