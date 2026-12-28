// The program imports a dependency that implements Map.cast and uses none of it. A map of the SDK still goes through the SDK's
// own cast, which is not code that is read: what it holds must come out.
import 'dart:convert';

import 'package:wrap/wrap.dart';

String source() => '';
void sink(Object? s) {}

void castIndex() => sink({'a': source()}.cast<String, Object>()['a']);

void castKeys() => sink({source(): 1}.cast<String, Object>().keys.first);

void castDecoded() => sink((jsonDecode(source()) as Map).cast<String, dynamic>());

// no value to give: no finding
void castClean() => sink({'a': 'b'}.cast<String, Object>()['a']);
