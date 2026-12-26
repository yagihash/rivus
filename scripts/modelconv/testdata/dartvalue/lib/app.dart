// The redirect of dart_frog is called through a function value, which writes no argument names: each sink of the row
// reads the whole call.
//
// app.jsonl is what the Dart extractor writes for this package (after `dart pub get`), so that the test runs without
// Dart: `rivus-dart . > app.jsonl`, run in testdata/dartvalue. Write it again after a change to this file.
import 'package:dart_frog/dart_frog.dart';

String own() => 'x';

Response viaValue() {
  final make = Response.movedPermanently;
  return make(location: own(), body: 'moved');
}
