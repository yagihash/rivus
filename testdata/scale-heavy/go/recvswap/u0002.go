package main

func d2(spine []*Node) {
	spine[4].put(source(5), 1, 3)
	spine[5].put(1, 1, 3)
}

func s_d2(spine []*NodeS) {
	spine[4].put(sourceString(5), "a", 3)
	spine[5].put("a", "a", 3)
}
