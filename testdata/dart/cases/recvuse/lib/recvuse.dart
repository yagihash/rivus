// The shapes of a use at the receiver (used_as at: recv of rules.yaml). Each function has its own source.

String source() => '';

class Q {
  Q(this.text);
  final String text;

  void run(String extra) {}

  String get body => text;
}

void method() {
  Q(source()).run('c');
}

void getter() {
  Q(source()).body;
}


void cascadeOnly() {
  Q(source())..run('c');
}

void argOnly() {
  Q('c').run(source());
}

void cleanGetter() {
  Q('c').body;
}

// A top-level function has no receiver.
void plain(String s) {}

void noReceiver() {
  plain(source());
}
