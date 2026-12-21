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

Rec tainted() => Rec(source(), '', '');

void chainAFound() => sink(chain(tainted()).a);
void chainBClean() => sink(chain(tainted()).b);
void copyAFound() => sink(copy(tainted()).a);
void copyCClean() => sink(copy(tainted()).c);
void partialAFound() => sink(partial(tainted()).a);
void partialCClean() => sink(partial(tainted()).c);
void movedBFound() => sink(moved(tainted()).b);
void movedAClean() => sink(moved(tainted()).a);
