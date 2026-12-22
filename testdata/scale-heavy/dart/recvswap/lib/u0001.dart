import 'bench.dart';
import 'tree.dart';

void d1(List<Node> spine) {
  spine[5].put(1, 1, 3);
  spine[0].put(source(3), source(8), 3);
  spine[1].put(1, 1, 3);
  spine[2].put(source(4), 1, 3);
  spine[3].put(1, source(9), 3);
}

void s_d1(List<NodeS> spine) {
  spine[5].put('a', 'a', 3);
  spine[0].put(sourceString(3), sourceString(8), 3);
  spine[1].put('a', 'a', 3);
  spine[2].put(sourceString(4), 'a', 3);
  spine[3].put('a', sourceString(9), 3);
}
