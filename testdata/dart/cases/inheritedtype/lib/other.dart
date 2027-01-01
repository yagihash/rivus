// A `_w` of this library is not the `_w` of main.dart: a Foreign runs the one of PrivateBase when main.dart calls it.
import 'main.dart';

class Foreign extends PrivateBase {
  void _w(String s) {}
}

void privateAcross() => Foreign().go(source());
