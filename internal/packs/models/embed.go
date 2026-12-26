// Package models embeds the model files of the packs that rivus ships. They are read with the built-in model files and
// the rule file (package builtin), which say together what the rows are used as.
package models

import "embed"

// Files holds the model files, `<lang>-<name>.yaml`.
//
//go:embed *.yaml
var Files embed.FS
