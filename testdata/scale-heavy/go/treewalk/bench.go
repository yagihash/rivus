package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type lane struct {
	name    string
	sources int
	run     func()
}

type pass struct {
	Lane  string      `json:"lane"`
	Src   int         `json:"src"`
	Val   int         `json:"val"`
	Sinks map[int]any `json:"sinks"`
}

var (
	selLane string
	selSrc  = -1
	selVal  int
	sinks   = map[int]any{}
)

func source(k int) int {
	if selLane == "int" && selSrc == k {
		return selVal
	}
	return 100 + k
}

func sourceString(k int) string {
	if selLane == "string" && selSrc == k {
		return "src" + strconv.Itoa(selVal)
	}
	return "c" + strconv.Itoa(k)
}

func sink(j, v int) { sinks[j] = v }

func sinkString(j int, v string) { sinks[j] = v }

func main() {
	if len(os.Args) == 1 {
		for _, l := range lanes {
			l.run()
		}
		return
	}
	if len(os.Args) != 3 || os.Args[1] != "-flows" {
		fmt.Fprintln(os.Stderr, "usage: bench [-flows v1,v2,...]")
		os.Exit(2)
	}
	var vals []int
	for _, s := range strings.Split(os.Args[2], ",") {
		v, err := strconv.Atoi(s)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		vals = append(vals, v)
	}
	passes := []pass{}
	for _, l := range lanes {
		for k := 0; k < l.sources; k++ {
			for _, v := range vals {
				sinks = map[int]any{}
				selLane, selSrc, selVal = l.name, k, v
				l.run()
				passes = append(passes, pass{l.name, k, v, sinks})
			}
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(passes); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
