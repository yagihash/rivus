// `dart pub get` was not run for this package (no .dart_tool/package_config.json): the functions are named file:..., not
// package:nopubget/main.dart#..., so the rules that name package:... do not match.
String source() => 'x';
void sink(String s) {}
void main() { sink(source()); }
