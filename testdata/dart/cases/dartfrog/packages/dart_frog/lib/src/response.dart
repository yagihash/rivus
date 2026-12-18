part of '_internal.dart';

class Response {
  Response({int statusCode = 200, String? body, Map<String, Object>? headers});
  Response.bytes({int statusCode = 200, List<int>? body, Map<String, Object>? headers});
  Response.json({int statusCode = 200, Object? body, Map<String, Object> headers = const {}});
  Response.stream({int statusCode = 200, Stream<List<int>>? body, Map<String, Object>? headers});
  Response.movedPermanently({required String location, String? body, Map<String, Object> headers = const {}});
}
