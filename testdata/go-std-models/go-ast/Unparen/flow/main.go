package main

import (
	"go/ast"

	"rivuslab/lab"
)

func main() {
	lab.SinkAny(ast.Unparen(lab.SourceExpr()))
}
