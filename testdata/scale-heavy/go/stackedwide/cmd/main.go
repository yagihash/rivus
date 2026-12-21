package main

import (
	"scale/model"
	"scale/p00"
	"scale/sw"
)

func main() {
	r := &model.Rec{}
	p00.F0(r, "")
	sw.Run()
}
