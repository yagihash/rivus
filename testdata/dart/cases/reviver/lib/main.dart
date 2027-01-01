// jsonDecode and JsonCodec.decode call the reviver they are given with each key and value of the text, and what it returns
// is in the result. A function whose name ends in N has a finding from its source, one that ends in C has none.
// (internal/taint/dartreviver_test.go)
import 'dart:convert';
import 'lib.dart';

void valueN() { jsonDecode(source(), reviver: (k, v) { sink(v); return v; }); }
void keyN() { jsonDecode(source(), reviver: (k, v) { sink(k); return v; }); }
void returnedN() { sink(jsonDecode('{}', reviver: (k, v) => source())); }
void codecN() { json.decode(source(), reviver: (k, v) { sink(v); return v; }); }
void codecReturnedN() { sink(json.decode('{}', reviver: (k, v) => source())); }
void unreadC() { source(); jsonDecode('{}', reviver: (k, v) { sink(k); sink(v); return v; }); }
void constantC() { jsonDecode(source(), reviver: (k, v) { sink(1); return v; }); }
void codecC() { source(); json.decode('{}', reviver: (k, v) { sink(k); sink(v); return v; }); }

// the text and the reviver come from other functions
Object? show(Object? k, Object? v) { sink(v); return v; }
void decodeIt(String s) { jsonDecode(s, reviver: show); }
void acrossN() { decodeIt(source()); }
void acrossC() { source(); decodeIt('{}'); }

Object? read(Object? k, Object? v) => source();
Object? decodeRead() => jsonDecode('{}', reviver: read);
void acrossReturnedN() { sink(decodeRead()); }
Object? keep(Object? k, Object? v) => 1;
Object? decodeKeep() => jsonDecode('{}', reviver: keep);
void acrossReturnedC() { source(); sink(decodeKeep()); }

// the reviver is a parameter: which function it is is not told there, and the call has a note
void given(Object? Function(Object?, Object?) f) => jsonDecode(source(), reviver: f);
