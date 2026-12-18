part of '_internal.dart';

class RequestContext {
  RequestContext(this.request);
  final Request request;
  T read<T>() => throw UnimplementedError();
}
