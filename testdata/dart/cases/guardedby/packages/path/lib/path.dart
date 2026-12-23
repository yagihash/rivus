// A stand-in of package:path (the part the fixture calls).
bool isWithin(String parent, String child) => child.startsWith(parent);
String join(String a, String b) => '$a/$b';
