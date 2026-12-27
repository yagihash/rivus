import 'dart:io';

class Req {
  String q = '';
  String value() => q;
}

void sink(String s) {}

void receiver(Req r) => sink(r.value());

void argument(Req r) => sink(r.q);

String plain(String s) => s;

void main() {
  receiver(Req());
  argument(Req());
  sink(plain(''));
  sink(stdin.readLineSync()!);
}
