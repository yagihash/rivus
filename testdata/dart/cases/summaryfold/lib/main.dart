class Rec {
  String a;
  String b;
  String c;
  Rec(this.a, this.b, this.c);
}

String source() => 'x';
void sink(String s) {}

// Copies every field to the same field: its summary may be folded.
Rec copy(Rec r) => Rec(r.a, r.b, r.c);
Rec chain(Rec r) => copy(copy(r));

// Copies some of the fields: not folded.
Rec partial(Rec r) => Rec(r.a, r.b, '');

// Moves a field to another: not folded.
Rec moved(Rec r) => Rec(r.b, r.a, r.c);

// Has a field that Rec does not have.
class Wide {
  String a;
  String b;
  String c;
  String d;
  Wide(this.a, this.b, this.c, this.d);
}

// Copies every field of Rec into a wider type: not folded, d is not written from r.
Wide toWide(Rec r) {
  final w = Wide('', '', '', '');
  w.a = r.a;
  w.b = r.b;
  w.c = r.c;
  return w;
}

// Assigns every field to a value of the same type: may be folded.
Rec assigned(Rec r) {
  final o = Rec('', '', '');
  o.a = r.a;
  o.b = r.b;
  o.c = r.c;
  return o;
}

// A source in the rules: the whole value is tainted.
Rec whole() => Rec('', '', '');

void wideDClean() => sink(toWide(whole()).d);
void wideAFound() => sink(toWide(whole()).a);

Rec tainted() => Rec(source(), '', '');

void chainAFound() => sink(chain(tainted()).a);
void chainBClean() => sink(chain(tainted()).b);
void copyAFound() => sink(copy(tainted()).a);
void copyCClean() => sink(copy(tainted()).c);
void partialAFound() => sink(partial(tainted()).a);
void partialCClean() => sink(partial(tainted()).c);
void movedBFound() => sink(moved(tainted()).b);
void movedAClean() => sink(moved(tainted()).a);
void assignedAFound() => sink(assigned(tainted()).a);
