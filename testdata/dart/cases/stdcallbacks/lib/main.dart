// Functions that the core library calls on the function values it is given (Iterable.forEach, map, where, List.sort, ...):
// the call graph has an edge from the call to the function (the rows of calls of the built-in model), or says that
// there may be more when the function value is not known.

class Item {
  final String v;
  Item(this.v);
}

void use(String s) {}

int byLength(String a, String b) => a.length - b.length;

void c_forEach(List<String> xs) {
  xs.forEach((x) => use(x));
}

void c_mapList(List<String> xs) {
  final ys = xs.map((x) => x + '!').toList();
}

void c_where(List<String> xs) {
  final ys = xs.where((x) => x.isNotEmpty).toList();
}

void c_sortCb(List<String> xs) {
  xs.sort((a, b) => a.length - b.length);
}

void c_tearoff(List<String> xs) {
  xs.forEach(use);
}

void c_ctorRef(List<String> xs) {
  final ys = xs.map(Item.new).toList();
}

void c_sortTearoff(List<String> xs) {
  xs.sort(byLength);
}

void c_unknown(List<String> xs, void Function(String) f) {
  xs.forEach(f);
}
