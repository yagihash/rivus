// Future.then: the result is what the callback returns (a Future of it is flattened), not the value the
// Future holds. The names say what is expected: t_* reach the sink, q_* stay quiet, u_* give a source whose
// callback is not known (the finding is reported, and it says the call was assumed: assumed_call).
String source() => 'x';
void sink(Object? o) {}

String id(String s) => s;
String clean(String s) => 'const';
Future<String> futId(String s) async => s;
Future<String> futClean(String s) async => 'const';

Future<void> t_named() async => sink(await Future.value(source()).then(id));
Future<void> t_closure() async => sink(await Future.value(source()).then((s) => s + '!'));
Future<void> t_tearoff_future() async => sink(await Future.value(source()).then(futId));
Future<void> t_closure_future() async => sink(await Future.value(source()).then((s) async => s));

Future<void> q_tearoff_const() async => sink(await Future.value(source()).then(clean));
Future<void> q_closure_const() async => sink(await Future.value(source()).then((s) => 'k'));
Future<void> q_future_const() async => sink(await Future.value(source()).then(futClean));

// the callback is a parameter: no function is known, so the result may carry the value
Future<void> u_param(String Function(String) cb) async => sink(await Future.value(source()).then(cb));
Future<void> u_param_future(Future<String> Function(String) cb) async => sink(await Future.value(source()).then(cb));
