part of '_internal.dart';

class Request {
  Request(this.uri, {this.headers = const {}, this.text = ''});
  final Uri uri;
  final Map<String, String> headers;
  final String text;
  Uri get url => uri;
  Future<String> body() async => text;
  Future<dynamic> json() async => jsonDecode(text);
  Future<FormData> formData() async => FormData(fields: Uri.splitQueryString(text));
  Stream<List<int>> bytes() => Stream.value(utf8.encode(text));
}
