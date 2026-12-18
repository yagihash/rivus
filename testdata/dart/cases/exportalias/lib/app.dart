import 'package:lib1/lib1.dart';

// the flows go through what lib1 shows (Req, run, Open) and are named where they are declared (lib1/src/...)
void fromMethod(Req r) {
  run(r.url());
}

void fromParam(Open o) {
  run(o.name);
}
