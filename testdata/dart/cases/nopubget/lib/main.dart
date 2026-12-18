// `dart pub get` was not run for this package (no .dart_tool/package_config.json): the imports do not resolve.
String source() => 'x';
void sink(String s) {}
void main() { sink(source()); }
