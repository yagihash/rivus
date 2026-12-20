package configreads

import (
	"flag"
	"os"

	"example.com/cases/lib"
)

// An environment variable and a flag are the deployment's value: what is given to the call (the name, the default) is
// not returned in it. A file that is read from a path of the attacker's choice is the attacker's: the path flows to the
// content.

func Env() {
	name := lib.Source() // @source(cfg_env)
	v := os.Getenv(name)
	lib.Sink(v) // @sink(none)
}

func Flag() {
	def := lib.Source() // @source(cfg_flag)
	p := flag.String("x", def, "usage")
	lib.Sink(*p) // @sink(none)
}

func File() {
	path := lib.Source()      // @source(cfg_file)
	b, _ := os.ReadFile(path) // @sink(cfg_file)
	lib.Sink(string(b))       // @sink(cfg_file)
}
