package main

import (
	"scale/model"
	"scale/p00"
	"scale/wc"
)

func main() {
	r := &model.Rec{}
	p00.F0(r, "")
	wc.Run()
}
