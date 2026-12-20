package main

import (
	"log/slog"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(slog.Float64(lab.Source(), 1))
}
