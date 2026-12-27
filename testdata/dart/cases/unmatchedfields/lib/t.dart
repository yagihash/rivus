// No T is made: nothing but the declaration names the field `declared`.
class T {
  String? read;
  String? written;
  String? declared;
}

String? use(T t) {
  t.written = 'x';
  return t.read;
}

void main() => print(use);
