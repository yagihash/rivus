// Calls of functions whose model moves a value into a field of the result, of an argument or of the receiver
// (`to: result.url`). The bodies give nothing back: what moves is what the model says. A function named want... has a
// finding, and one named no... has none.

class Inner {
  String url = '';
  String other = '';
}

class Res {
  String url = '';
  String other = '';
  String value = '';
  Inner inner = Inner();
}

class Box {
  Res res = Res();
}

class Client {
  String addr = '';
  String name = '';
  void set(String a, String v) {}
}

String get() => '';
void out(String s) {}
void outRes(Res r) {}

Res make(String a, String v) => Res();
Res nested(String a, String v) => Res();
Object anyRes(String a, String v) => Res();
Res move(Res r) => Res();
Res quoted(String a, String v) => Res();
void fill(String a, String v, Res r) {}
void fillAll(String a, String v, List<Res> r) {}

void wantValue() => out(make('', get()).url);
void noValue() => out(make('', get()).other);

void wantNested() => out(nested('', get()).inner.url);
void noNested() => out(nested('', get()).inner.other);

void wantCast() => out((anyRes('', get()) as Res).url);
void noCast() => out((anyRes('', get()) as Res).other);

void wantWhole() => outRes(make('', get()));

void wantFromField() => out(move(Res()..url = get()).url);
void noFromField() => out(move(Res()..other = get()).url);
void noFromFieldTo() => out(move(Res()..url = get()).other);

void wantQuoted() => out(quoted('', get()).value);
void noQuoted() => out(quoted('', get()).url);

void wantStored() {
  final b = Box()..res = make('', get());
  out(b.res.url);
}

void noStored() {
  final b = Box()..res = make('', get());
  out(b.res.other);
}

void wantList() {
  final rs = [make('', get())];
  out(rs[0].url);
}

void noList() {
  final rs = [make('', get())];
  out(rs[0].other);
}

Res viaMake(String v) => make('', v);
void wantWrapper() => out(viaMake(get()).url);
void noWrapper() => out(viaMake(get()).other);

void wantArg() {
  final r = Res();
  fill('', get(), r);
  out(r.url);
}

void noArg() {
  final r = Res();
  fill('', get(), r);
  out(r.other);
}

// the elements of a list are not told apart from the list by its type: written whole
void wantElems() {
  final rs = [Res()];
  fillAll('', get(), rs);
  out(rs[0].url);
}

void wantRecv() {
  final c = Client()..set('', get());
  out(c.addr);
}

void noRecv() {
  final c = Client()..set('', get());
  out(c.name);
}
