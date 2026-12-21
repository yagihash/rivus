package main

import (
	"scale/model"
	"scale/p00"
	"scale/wm"
)

func main() {
	r := &model.Rec{}
	p00.F0(r, "")
	wm.Run()
}
