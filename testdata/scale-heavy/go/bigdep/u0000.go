package main

import "biglib"

func u0() {
	sink(0, biglib.Pass0(source(0)))
}

func s_u0() {
	sinkString(0, biglib.SPass0(sourceString(0)))
}

func u1() {
	sink(1, biglib.Store1(source(1)))
}

func s_u1() {
	sinkString(1, biglib.SStore1(sourceString(1)))
}

func u2() {
	f := func(v int) { sink(2, v) }
	biglib.Cb2(source(2), f)
}

func s_u2() {
	f := func(v string) { sinkString(2, v) }
	biglib.SCb2(sourceString(2), f)
}

func u3() {
	sink(3, biglib.Drop3(source(3)))
}

func s_u3() {
	sinkString(3, biglib.SDrop3(sourceString(3)))
}

func u4() {
	sink(4, biglib.StoreOther4(source(4)))
}

func s_u4() {
	sinkString(4, biglib.SStoreOther4(sourceString(4)))
}
