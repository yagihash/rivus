/// A type that rules.yaml (body_replaced_types, own_code) takes the code of: its constructors, methods and closures are
/// not analysed, but for the method that has a reads_body row.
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
