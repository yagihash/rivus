// A server that reads its HttpRequests with `await for` instead of `listen`: what the loop receives is user input as
// the parameter of a handler is. The `q_` functions are the controls.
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

Stream<String> words() async* {
  yield 'ls';
}

Future<void> q_strings() async {
  await for (final w in words()) {
    await Process.run('sh', ['-c', w]);
  }
}

Future<void> q_port(HttpServer web) async {
  await Process.run('sh', ['-c', '${web.port}']);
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
  await q_strings();
  await q_port(web);
}
