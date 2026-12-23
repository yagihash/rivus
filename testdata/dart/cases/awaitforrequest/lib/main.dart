// A server that reads its HttpRequests with `await for` or with the members of its Stream (`first`, `toList`) instead
// of `listen`: what is received is user input as the parameter of a handler is. The `q_` functions are the controls.
import 'dart:io';

Future<void> t_final() async {
  final web = await HttpServer.bind('localhost', 8080);
  await for (final q in web) {
    await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
  }
}

Future<void> t_typed(HttpServer web) async {
  await for (HttpRequest q in web) {
    await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
  }
}

Future<void> t_bind() async {
  await for (final q in await HttpServer.bind('localhost', 8081)) {
    await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
  }
}

Future<void> t_identifier(Stream<HttpRequest> web) async {
  HttpRequest q;
  await for (q in web) {
    await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
  }
}

Future<void> t_element(HttpServer web) async {
  final all = [
    await for (final q in web) await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']),
  ];
  print(all);
}

Future<void> t_dynamic(Stream<dynamic> web) async {
  await for (HttpRequest q in web) {
    await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
  }
}

Future<void> t_identifier_dynamic(Stream<dynamic> web) async {
  HttpRequest q;
  await for (q in web) {
    await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
  }
}

Future<void> t_element_dynamic(Stream<dynamic> web) async {
  HttpRequest q;
  final all = [
    await for (q in web) await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']),
  ];
  print(all);
}

late HttpRequest lastRequest;

Future<void> t_toplevel_dynamic(Stream<dynamic> web) async {
  await for (lastRequest in web) {
    await Process.run('sh', ['-c', lastRequest.uri.queryParameters['q'] ?? '']);
  }
}

Future<void> t_first(HttpServer web) async {
  final q = await web.first;
  await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
}

Future<void> t_last(HttpServer web) async {
  final q = await web.last;
  await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
}

Future<void> t_single(HttpServer web) async {
  final q = await web.single;
  await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
}

Future<void> t_first_where(HttpServer web) async {
  final q = await web.firstWhere((r) => true);
  await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
}

Future<void> t_last_where(HttpServer web) async {
  final q = await web.lastWhere((r) => true);
  await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
}

Future<void> t_single_where(HttpServer web) async {
  final q = await web.singleWhere((r) => true);
  await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
}

Future<void> t_element_at(HttpServer web) async {
  final q = await web.elementAt(0);
  await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
}

Future<void> t_reduce(HttpServer web) async {
  final q = await web.reduce((a, b) => b);
  await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
}

Future<void> t_to_list(HttpServer web) async {
  for (final q in await web.toList()) {
    await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
  }
}

Future<void> t_to_set(HttpServer web) async {
  for (final q in await web.toSet()) {
    await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
  }
}

Future<void> t_in_place(HttpServer web) async {
  await Process.run('sh', ['-c', (await web.first).uri.queryParameters['q'] ?? '']);
}

Future<void> t_later(HttpServer web) async {
  final next = web.first;
  final q = await next;
  await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
}

Future<void> t_bound<T extends HttpRequest>(Stream<T> web) async {
  await for (final q in web) {
    await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
  }
}

Future<void> t_bound_stream<S extends Stream<HttpRequest>>(S web) async {
  await for (final q in web) {
    await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
  }
}

Future<void> t_bound_first<T extends HttpRequest>(Stream<T> web) async {
  final q = await web.first;
  await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
}

Stream<String> words() async* {
  yield 'ls';
}

Future<void> q_strings() async {
  await for (final w in words()) {
    await Process.run('sh', ['-c', w]);
  }
}

Future<void> q_first() async {
  await Process.run('sh', ['-c', await words().first]);
}

Future<void> q_to_list() async {
  for (final w in await words().toList()) {
    await Process.run('sh', ['-c', w]);
  }
}

Future<void> q_bound<T extends String>(Stream<T> names) async {
  await for (final w in names) {
    await Process.run('sh', ['-c', w]);
  }
}

Future<void> q_length(HttpServer web) async {
  await Process.run('sh', ['-c', '${await web.length}']);
}

Future<void> q_port(HttpServer web) async {
  await Process.run('sh', ['-c', '${web.port}']);
}

// The function of a tear-off is one for every receiver of the member: the request of this one must not reach the next one.
Future<void> t_tear(HttpServer web) async {
  final f = web.toList;
  for (final q in await f()) {
    await Process.run('sh', ['-c', q.uri.queryParameters['q'] ?? '']);
  }
}

Future<void> q_tear() async {
  final f = words().toList;
  for (final w in await f()) {
    await Process.run('sh', ['-c', w]);
  }
}

Future<void> main() async {
  final web = await HttpServer.bind('localhost', 8080);
  await t_final();
  await t_typed(web);
  await t_bind();
  await t_identifier(web);
  await t_element(web);
  await t_dynamic(web);
  await t_identifier_dynamic(web);
  await t_element_dynamic(web);
  await t_toplevel_dynamic(web);
  await t_first(web);
  await t_last(web);
  await t_single(web);
  await t_first_where(web);
  await t_last_where(web);
  await t_single_where(web);
  await t_element_at(web);
  await t_reduce(web);
  await t_to_list(web);
  await t_to_set(web);
  await t_in_place(web);
  await t_later(web);
  await t_bound(web);
  await t_bound_stream(web);
  await t_bound_first(web);
  await q_strings();
  await q_first();
  await q_to_list();
  await q_bound(words());
  await q_length(web);
  await q_port(web);
  await t_tear(web);
  await q_tear();
}
