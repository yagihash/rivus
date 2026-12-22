import 'bench.dart';
import 'tree.dart';

void d2(List<Node> spine) {
  spine[4].put(source(5), 1, 3);
  spine[5].put(1, 1, 3);
}

void s_d2(List<NodeS> spine) {
  spine[4].put(sourceString(5), 'a', 3);
  spine[5].put('a', 'a', 3);
}
