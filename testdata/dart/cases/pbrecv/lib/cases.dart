// A function whose name ends in Y has a finding at its sink, one that ends in N has none.
import 'lib.dart';
import 'user.pb.dart';

void sameFieldY() {
  final m = User();
  m.name = source();
  sink(m.name);
}

void otherFieldN() {
  final m = User();
  m.name = source();
  sink(m.email);
}

void factorySameFieldY() {
  final m = User(name: source());
  sink(m.name);
}

void factoryOtherFieldN() {
  final m = User(name: source());
  sink(m.email);
}

void _fill(User m) {
  m.name = source();
}

void filledByCalleeY() {
  final m = User();
  _fill(m);
  sink(m.name);
}

void filledByCalleeOtherFieldN() {
  final m = User();
  _fill(m);
  sink(m.email);
}

void _showName(User m) {
  sink(m.name);
}

void _showEmail(User m) {
  sink(m.email);
}

void readByCalleeY() {
  final m = User();
  m.name = source();
  _showName(m);
}

// a function of its own: a sink that is shared with the case above would have its finding whatever this one does
void readByCalleeOtherFieldN() {
  final m = User();
  m.name = source();
  _showEmail(m);
}

void roundTripY() {
  final m = User(name: source());
  sink(User.fromBuffer(m.writeToBuffer()).name);
}

void toStringY() {
  final m = User(name: source());
  sink(m.toString());
}

void writeToJsonY() {
  final m = User(name: source());
  sink(m.writeToJson());
}

// the accessors that take a tag number (2 is the tag of email) reach every part: a tag is not an index
void setFieldThenNameY() {
  final m = User();
  m.setField(2, source());
  sink(m.name);
}

void getFieldY() {
  final m = User(name: source());
  sink(m.getField(2));
}

// an index that is not a constant is every part
void readAtY(int i) {
  final m = User(name: source());
  sink(m.at(i));
}

void writeAtY(int i) {
  final m = User();
  m.putAt(i, source());
  sink(m.email);
}

void constantThroughParameterY() {
  final m = User(name: source());
  sink(m.at(1));
}

void setFieldThenEmailY() {
  final m = User();
  m.setField(2, source());
  sink(m.email);
}

void interpolationY() {
  final m = User(name: source());
  sink('$m');
}

// the methods of the extensions of GeneratedMessage
void deepCopyY() {
  final m = User(name: source());
  sink(m.deepCopy().name);
}

void toTextFormatY() {
  final m = User(name: source());
  sink(m.toTextFormat());
}

void mergeFromJsonY() {
  final m = User()..mergeFromJson(source());
  sink(m.name);
}

void mergeFromMessageY() {
  final m = User()..mergeFromMessage(User(name: source()));
  sink(m.name);
}

// copyWith hands the copy to its callback: what the callback writes is in what it returns
void copyWithWriteY() {
  final m = User().copyWith((b) {
    b.name = source();
  });
  sink(m.name);
}

void copyWithCapturedY() {
  final s = source();
  final m = User().copyWith((b) => b.name = s);
  sink(m.name);
}
