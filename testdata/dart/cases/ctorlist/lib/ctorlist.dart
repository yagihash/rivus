// A list of objects that is given to a constructor and kept in a field (the shape of rivus-bench's depth--rd-3). The field of an
// element that was written reaches the same field of the object read back through the holder, and no other field of it
// (internal/taint/summary_apply.go, fieldPrefix). A function whose name ends in F has a flow, one that ends in C has none.
// (cmd/rivus/dart_ctorlist_test.go)
import 'lib.dart';

class File {
  final String id;
  final String other;
  File(this.id, this.other);
}

class Fs {
  final List<File> files;
  Fs(this.files);
}

void idF() {
  final fs = Fs([File(source(), 'k')]);
  sink(fs.files[0].id);
}

void idOtherC() {
  final fs = Fs([File(source(), 'k')]);
  sink(fs.files[0].other);
}

void otherF() {
  final fs = Fs([File('k', source())]);
  sink(fs.files[0].other);
}

void otherIdC() {
  final fs = Fs([File('k', source())]);
  sink(fs.files[0].id);
}

// through a function that returns the holder
Fs same(Fs f) => f;

void retIdF() {
  final fs = same(Fs([File(source(), 'k')]));
  sink(fs.files[0].id);
}

void retIdOtherC() {
  final fs = same(Fs([File(source(), 'k')]));
  sink(fs.files[0].other);
}
