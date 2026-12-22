import 'hub.dart';

void stir0(Hub h, int x) {
  h.swap(0, 1);
  h.fire(0, x);
  h.swap(0, 1);
  h.all(x);
  h.swap(1, 2);
  h.fire(1, x);
  h.swap(1, 2);
  h.all(x);
}

void s_stir0(s_Hub h, String x) {
  h.swap(0, 1);
  h.fire(0, x);
  h.swap(0, 1);
  h.all(x);
  h.swap(1, 2);
  h.fire(1, x);
  h.swap(1, 2);
  h.all(x);
}
