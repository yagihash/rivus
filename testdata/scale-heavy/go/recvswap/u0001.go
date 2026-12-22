package main

func d1(spine []*Node) {
	spine[5].put(1, 1, 3)
	spine[0].put(source(3), source(8), 3)
	spine[1].put(1, 1, 3)
	spine[2].put(source(4), 1, 3)
	spine[3].put(1, source(9), 3)
}

func s_d1(spine []*NodeS) {
	spine[5].put("a", "a", 3)
	spine[0].put(sourceString(3), sourceString(8), 3)
	spine[1].put("a", "a", 3)
	spine[2].put(sourceString(4), "a", 3)
	spine[3].put("a", sourceString(9), 3)
}
