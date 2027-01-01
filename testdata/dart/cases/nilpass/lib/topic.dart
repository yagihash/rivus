// A function that takes its own value where a caller gives none (`a ?? this.a`). A caller that gives a value which is not
// null has no flow of the function's own value: a function whose name ends in F has a flow, one that ends in C has none.
import 'lib.dart';

// what this constructor makes is what it is given, null included
extension type Wrapped(String? value) {}

class Doc {
  final String author;
  Doc({this.author = ''});

  Doc copy({String? author}) => Doc(author: author ?? this.author);
  Doc assign({String? author}) {
    author ??= this.author;
    return Doc(author: author);
  }

  Doc check(String? author) {
    if (author == null) author = this.author;
    return Doc(author: author);
  }

  Doc other(String? author) => Doc(author: author != null ? author : this.author);
  // the own author stands unless one is given: the side of null does nothing but join
  Doc kept(String? author) {
    var out = this.author;
    if (author != null) out = author;
    return Doc(author: out);
  }

  // what is given decides whether the function's own author is taken
  String of(Doc? d) => d != null ? 'given' : author;
  String listed(List<int>? l) => l != null ? 'given' : author;
  String called(void Function()? f) => f != null ? 'given' : author;

  String wrapped(Wrapped? w) => w != null ? 'given' : author;

  // the parameter is replaced before it is compared: what the caller gave says nothing
  Doc replaced(String? author) {
    author = maybe();
    author ??= this.author;
    return Doc(author: author);
  }

  // a closure may write the parameter before it is compared
  Doc cleared(String? author) {
    final clear = () => author = null;
    clear();
    return Doc(author: author ?? this.author);
  }
}

// relay and relay2 only pass author on, one and two calls away from the comparison
Doc relay(Doc d, String? author) => d.copy(author: author);
Doc relay2(Doc d, String? author) => relay(d, author);

const editor = 'editor';
final String? chosen = maybe();
String? shared;
String? mutable = 'x';
String? maybe() => shared;

void literalC() {
  sink(Doc(author: source()).copy(author: 'editor').author);
}

void constantC() {
  sink(Doc(author: source()).copy(author: editor).author);
}

void assignC() {
  sink(Doc(author: source()).assign(author: editor).author);
}

void checkC() {
  sink(Doc(author: source()).check(editor).author);
}

void otherC() {
  sink(Doc(author: source()).other(editor).author);
}

void keptC() {
  sink(Doc(author: source()).kept(editor).author);
}

void keptRuntimeF() {
  sink(Doc(author: source()).kept(maybe()).author);
}

void relayedC() {
  sink(relay2(Doc(author: source()), editor).author);
}

void objectC() {
  sink(Doc(author: source()).of(Doc()));
}

void listC() {
  sink(Doc(author: source()).listed([1]));
}

void functionC() {
  sink(Doc(author: source()).called(maybe));
}

void closureC() {
  sink(Doc(author: source()).called(() {}));
}

void omittedF() {
  sink(Doc(author: source()).copy().author);
}

void nullF() {
  sink(Doc(author: source()).copy(author: null).author);
}

void runtimeF() {
  sink(Doc(author: source()).copy(author: maybe()).author);
}

// a final variable is not a const: it may hold null
void finalF() {
  sink(Doc(author: source()).copy(author: chosen).author);
}

// a variable that is not a const may be given null later
void mutableF() {
  mutable = null;
  sink(Doc(author: source()).copy(author: mutable).author);
}

void extensionTypeF() {
  sink(Doc(author: source()).wrapped(Wrapped(null)));
}

void assignOmittedF() {
  sink(Doc(author: source()).assign().author);
}

void checkRuntimeF() {
  sink(Doc(author: source()).check(maybe()).author);
}

void relayedRuntimeF() {
  sink(relay2(Doc(author: source()), maybe()).author);
}

void replacedF() {
  sink(Doc(author: source()).replaced(editor).author);
}

void clearedF() {
  sink(Doc(author: source()).cleared(editor).author);
}

void noObjectF() {
  sink(Doc(author: source()).of(null));
}

// one call gives a value and another none: each has its own analysis
void bothF() {
  final d = Doc(author: source());
  d.copy(author: editor);
  sink(d.copy().author);
}
