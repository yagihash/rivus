// Calls of functions whose model moves only a field of an argument or of the receiver (`from: arg0.url`). The bodies give
// nothing back: what moves is what the model says. A function named want... has a finding, and one named no... has none.

class Inner {
  String url = '';
  String other = '';
}

class Req {
  String url = '';
  String other = '';
  String value = '';
  Inner inner = Inner();
}

class Dst {
  String s = '';
}

class Client {
  String addr = '';
  String name = '';
  String address() => '';
  void take(Req r) {}
}

// A field that a subclass inherits is a field of the object.
class Sub extends Req {}

String get() => '';
Req getReq() => Req();
void out(String s) {}

String urlOf(Req r) => '';
String nestedOf(Req r) => '';
String valueOf(Req r) => '';
String addrOf(Req r) => '';
void into(Req r, Dst d) {}

void wantValue() => out(urlOf(Req()..url = get()));
void noValue() => out(urlOf(Req()..other = get()));

void wantNested() => out(nestedOf(Req()..inner = (Inner()..url = get())));
void noNested() => out(nestedOf(Req()
  ..inner = (Inner()..other = get())
  ..url = get()));

void wantInherited() => out(urlOf(Sub()..url = get()));
void noInherited() => out(urlOf(Sub()..other = get()));

// Only Client has addr: nothing could be told apart in a Req, so it is read whole.
void wantOtherType() => out(addrOf(Req()..other = get()));

void wantQuoted() => out(valueOf(Req()..value = get()));
void noQuoted() => out(valueOf(Req()..url = get()));

void wantRecv() => out((Client()..addr = get()).address());
void noRecv() => out((Client()..name = get()).address());

void wantWhole() => out(urlOf(getReq()));
void wantWholeNested() => out(nestedOf(getReq()));

String viaUrl(Req r) => urlOf(r);
void wantWrapper() => out(viaUrl(Req()..url = get()));
void noWrapper() => out(viaUrl(Req()..other = get()));
void wantWrapWhole() => out(viaUrl(getReq()));

void wantInto() {
  final d = Dst();
  into(Req()..url = get(), d);
  out(d.s);
}

void noInto() {
  final d = Dst();
  into(Req()..other = get(), d);
  out(d.s);
}

void wantToRecv() {
  final c = Client()..take(Req()..url = get());
  out(c.name);
}

void noToRecv() {
  final c = Client()..take(Req()..other = get());
  out(c.name);
}
