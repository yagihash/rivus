package main

import "biglib"

func u5() {
	f := func(v int) { sink(5, v) }
	biglib.CbConst5(source(5), f)
}

func s_u5() {
	f := func(v string) { sinkString(5, v) }
	biglib.SCbConst5(sourceString(5), f)
}
