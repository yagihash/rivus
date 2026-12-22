import 'bench.dart';
import 'tree.dart';

void d0(List<Node> spine) {
  spine[0].put(source(0), source(6), 3);
  spine[1].put(1, 1, 3);
  spine[2].put(source(1), 1, 3);
  spine[3].put(1, source(7), 3);
  spine[4].put(source(2), 1, 3);
}

void s_d0(List<NodeS> spine) {
  spine[0].put(sourceString(0), sourceString(6), 3);
  spine[1].put('a', 'a', 3);
  spine[2].put(sourceString(1), 'a', 3);
  spine[3].put('a', sourceString(7), 3);
  spine[4].put(sourceString(2), 'a', 3);
}
