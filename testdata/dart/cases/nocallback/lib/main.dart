// Calls that give a function to a library, and calls that give none. Where none is given for certain there is no note and
// nothing is assumed; each other function is named after what is given.
import 'dep.dart';
import 'lib.dart';

void omittedNamed() => send('m');

void omittedPositional() => sendAt('m');

void omittedResult() => sink(map(source()));

void explicitNull() => send('m', withScope: null);

void explicitNullResult() => sink(map(source(), f: null));

void bothNull(bool b) => sink(map(source(), f: b ? null : null));

void given() {
  final m = source();
  send(m, withScope: (s) {
    sink(m);
  });
}

void wrap(String m, {void Function(Object)? s}) => send(m, withScope: s);

void callsWrap() => wrap('m');

void param(String Function(String)? f) => sink(map(source(), f: f));

void branch(bool b) => sink(map(source(), f: b ? (v) => '' : null));
