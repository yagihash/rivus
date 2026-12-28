// A source that says its value is checked from the start (…Direct) beside the same value passed through a function
// that adds the check (…Passed): safe names the check, out does not.
class Record {
  String plain = '';
  String checked = '';
}

String source() => '';
String checkedSource() => '';
String chk(String s) => s.trim();
void each(void Function(String) f) {}
void checkedEach(void Function(String) f) {}
void safe(String s) {}
void out(String s) {}

void resultDirect() {
  final s = checkedSource();
  safe(s);
  out(s);
}

void resultPassed() {
  final s = chk(source());
  safe(s);
  out(s);
}

void fieldDirect(Record r) {
  safe(r.checked);
  out(r.checked);
}

void fieldPassed(Record r) {
  final s = chk(r.plain);
  safe(s);
  out(s);
}

void callbackDirect() {
  checkedEach(callbackDirectBody);
}

void callbackDirectBody(String s) {
  safe(s);
  out(s);
}

void callbackPassed() {
  each(callbackPassedBody);
}

void callbackPassedBody(String s) {
  final c = chk(s);
  safe(c);
  out(c);
}

void parameterDirect(String s) {
  safe(s);
  out(s);
}

void parameterPassed(String s) {
  final c = chk(s);
  safe(c);
  out(c);
}

void joinedUnchecked() {
  safe(checkedSource() + source());
}

void variableUnchecked(bool b) {
  var s = checkedSource();
  if (b) {
    s = source();
  }
  safe(s);
}
