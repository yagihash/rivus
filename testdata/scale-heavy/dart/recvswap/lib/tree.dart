class Node {
  List<Node> kids = [];
  int s = 0;
  List<int> l = [];

  void put(int a, int b, int steps) {
    var n = this;
    for (var i = 0; i < steps; i++) {
      n.s = a;
      n.l.add(b);
      if (n.kids.isEmpty) {
        return;
      }
      n = n.kids[0];
    }
  }
}

List<Node> build(int nodes) {
  final spine = [Node()];
  for (var i = 0; i < nodes; i++) {
    spine[i].kids = [Node(), Node()];
    spine.add(spine[i].kids[0]);
  }
  return spine;
}

int sum(List<int> l) {
  var t = 0;
  for (final v in l) {
    t += v;
  }
  return t;
}

class NodeS {
  List<NodeS> kids = [];
  String s = '';
  List<String> l = [];

  void put(String a, String b, int steps) {
    var n = this;
    for (var i = 0; i < steps; i++) {
      n.s = a;
      n.l.add(b);
      if (n.kids.isEmpty) {
        return;
      }
      n = n.kids[0];
    }
  }
}

List<NodeS> s_build(int nodes) {
  final spine = [NodeS()];
  for (var i = 0; i < nodes; i++) {
    spine[i].kids = [NodeS(), NodeS()];
    spine.add(spine[i].kids[0]);
  }
  return spine;
}

String s_sum(List<String> l) => l.join();
