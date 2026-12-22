// Flows in files outside lib/, whose functions, classes and closures are named by the URI of the file.
import 'package:projectroot/lib.dart';

part 'part.dart';

class Box {
  String value = '';
}

String Function() keep(String v) => () => v;

void direct() => sink(source());

void throughClosure() => sink(keep(source())());

void throughField() {
  final b = Box()..value = source();
  read(b);
}

void read(Box b) => sink(b.value);

void main() {
  direct();
  throughClosure();
  throughField();
  throughPart();
}
