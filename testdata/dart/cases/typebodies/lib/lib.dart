/// A type that rules.yaml (a type in bodies.replaced_by_rows) takes the code of: its constructors, methods and closures are
/// not analysed, but for the method that has a bodies.read_anyway entry.
library;

String source() => 'x';
void sink(String s) {}

class Client {
  Client() {
    sink(source());
  }

  Client.named() {
    sink(source());
  }

  void run() {
    () {
      sink(source());
    }();
  }

  static void make() {
    sink(source());
  }

  void kept() {
    sink(source());
  }
}

class Other {
  void run() {
    sink(source());
  }
}

void caller() {
  final a = Client();
  Client.named();
  a.run();
  Client.make();
  a.kept();
  Other().run();
  sink(source());
}
