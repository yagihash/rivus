package main

import "example.com/third"

func option() { sink(third.New(third.WithV(src())).V) }

func partly() { sink(third.New(third.WithBoth(src())).W) }

func into() {
	var out string
	third.New(third.WithV(src()), third.Into(&out))
	sink(out)
}

func setterOfDep() {
	var out string
	third.Setter(&out)(src())
	sink(out)
}

func dropped() { sink(third.MadeThroughValue(src()).V) }
