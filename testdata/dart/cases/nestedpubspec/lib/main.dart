// The package itself is pub-got in the test; example/ has a pubspec.yaml of its own that was not (`dart pub get --no-example`).
String source() => 'x';
void sink(String s) {}
void main() { sink(source()); }
