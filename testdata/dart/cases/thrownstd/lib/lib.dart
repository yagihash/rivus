// The built-in models say what the functions of the SDK that parse or decode put in the exception they throw. The functions
// whose names end in N give their value to a sink; those that end in C do not.

import 'dart:convert';

String source() => 'x';
void sink(Object? x) {}

void intSourceN() {
  try {
    int.parse(source());
  } on FormatException catch (e) {
    sink(e.source);
  }
}

void intMessageC() {
  try {
    int.parse(source());
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void doubleSourceN() {
  try {
    double.parse(source());
  } on FormatException catch (e) {
    sink(e.source);
  }
}

void doubleMessageC() {
  try {
    double.parse(source());
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void bigIntSourceN() {
  try {
    BigInt.parse(source());
  } on FormatException catch (e) {
    sink(e.source);
  }
}

void bigIntMessageC() {
  try {
    BigInt.parse(source());
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void uriSourceN() {
  try {
    Uri.parse(source());
  } on FormatException catch (e) {
    sink(e.source);
  }
}

void uriMessageC() {
  try {
    Uri.parse(source());
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void dateTimeSourceN() {
  try {
    DateTime.parse(source());
  } on FormatException catch (e) {
    sink(e.source);
  }
}

void dateTimeMessageC() {
  try {
    DateTime.parse(source());
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void jsonDecodeSourceN() {
  try {
    jsonDecode(source());
  } on FormatException catch (e) {
    sink(e.source);
  }
}

void jsonDecodeMessageC() {
  try {
    jsonDecode(source());
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void jsonCodecSourceN() {
  try {
    json.decode(source());
  } on FormatException catch (e) {
    sink(e.source);
  }
}

void jsonCodecMessageC() {
  try {
    json.decode(source());
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void base64DecodeSourceN() {
  try {
    base64Decode(source());
  } on FormatException catch (e) {
    sink(e.source);
  }
}

void base64DecodeMessageC() {
  try {
    base64Decode(source());
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void base64CodecSourceN() {
  try {
    base64.decode(source());
  } on FormatException catch (e) {
    sink(e.source);
  }
}

void base64CodecMessageC() {
  try {
    base64.decode(source());
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void utf8SourceN() {
  try {
    utf8.decode(source().codeUnits);
  } on FormatException catch (e) {
    sink(e.source);
  }
}

void utf8MessageC() {
  try {
    utf8.decode(source().codeUnits);
  } on FormatException catch (e) {
    sink(e.message);
  }
}

// num.parse throws FormatException(input): the text is the message.
void numMessageN() {
  try {
    num.parse(source());
  } on FormatException catch (e) {
    sink(e.message);
  }
}

void numSourceC() {
  try {
    num.parse(source());
  } on FormatException catch (e) {
    sink(e.source);
  }
}

void wholeN() {
  try {
    int.parse(source());
  } on FormatException catch (e) {
    sink('$e');
  }
}

// int.tryParse throws nothing.
void tryParseC() {
  try {
    int.tryParse(source());
  } on FormatException catch (e) {
    sink(e.source);
  }
}

// The result still carries the value where it did.
void bigIntResultN() {
  sink(BigInt.parse(source()));
}

void base64ResultN() {
  sink(base64Decode(source()));
}

void dateTimeResultC() {
  sink(DateTime.parse(source()));
}
