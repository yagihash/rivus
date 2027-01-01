import 'lib.dart';

class Stored {
  final Loader load;
  Stored(this.load);
  String? get(String key) => load(key);
}

void inStore(void Function(Stored s) body) {
  body(Stored((k) {
    sink(k);
    return null;
  }));
}
