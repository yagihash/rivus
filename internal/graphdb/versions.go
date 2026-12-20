package graphdb

import (
	"fmt"

	"github.com/yagihash/rivus/internal/ir"
)

// VersionDifferences says where the file was made with other versions than this code has: the version of the IR and of each layer
// the file holds. They are not in the source hash (the hash is of the input), and a file of other versions is old all the same. A
// version the file does not record is a doubt, and a doubt is a difference.
func (in *Info) VersionDifferences() []string {
	var out []string
	if in.IRVersion != ir.SchemaVersion {
		out = append(out, fmt.Sprintf("ir_version: changed (%q -> %q)", in.IRVersion, ir.SchemaVersion))
	}
	for _, l := range in.Layers {
		want, ok := LayerVersions[l.Name]
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("layer %s: this version does not know it", l.Name))
		case want != l.Version:
			out = append(out, fmt.Sprintf("layer %s: version changed (%d -> %d)", l.Name, l.Version, want))
		}
	}
	return out
}
