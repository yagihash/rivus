package main

import (
	"hash/crc32"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(crc32.Checksum(lab.SourceBytes(), nil))
}
