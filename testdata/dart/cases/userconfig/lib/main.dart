// A function that a user's file says reads configuration (cmd/rivus/configreads_test.go).
String source() => 'x';
void sink(String s) {}
String sanitize(String s) => s;

final table = <String, bool>{};

bool readConf(String k) => table[k] ?? false;

String clean(String s, bool strict) {
  if (strict) {
    return sanitize(s);
  }
  return s;
}

// The condition decides what clean does: its value comes from readConf.
void decided() {
  sink(clean(source(), readConf('mode')));
}
