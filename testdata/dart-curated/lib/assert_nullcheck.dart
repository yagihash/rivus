import 'lib.dart';

// The message of an assert, and the null-check pattern `p?`: where the value goes when the
// assert fails and when the pattern does not match.

bool _cond() => source().isEmpty;

// the message is thrown as an AssertionError when the condition fails: a catch reads it
void assert_message_caught() {
  var x = 'none';
  try {
    assert(_cond(), source()); // @source(assert-msg)
  } on AssertionError catch (e) {
    x = e.message as String;
  }
  sink(x); // @sink(assert-msg)
}

// the message is a constant: the value that was there before goes on
void assert_const_message() {
  var x = source(); // @source(assert-const)
  try {
    assert(_cond(), 'fixed');
  } on AssertionError catch (e) {
    x = e.message as String;
  }
  sink(x); // @sink(assert-const)
}

// `p?` does not match null: the variable keeps the value it had (the source) on that path
void nullcheck_skip(String? o) {
  var r = source(); // @source(nullchk-skip)
  if (o case var x?) {
    r = x;
  }
  sink(r); // @sink(nullchk-skip)
}

// the value under the pattern goes into the variable it binds
void nullcheck_then() {
  final String? o = _cond() ? source() : null; // @source(nullchk-then)
  var r = 'none';
  if (o case var x?) {
    r = x;
  }
  sink(r); // @sink(nullchk-then)
}

// the pattern matches (not null) in every case, and the else is the null one: no source in it
void nullcheck_else_clean() {
  final String? o = _cond() ? 'a' : null;
  var r = 'none';
  if (o case var x?) {
    r = x;
  } else {
    r = 'else';
  }
  sink(r); // @sink(none)
}
