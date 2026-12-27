package ir

import (
	"net/url"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// ProjectRoot is the URI of the directory of the project as the IDs of its functions name it ("file:///dir/"), and ""
// when no ID names a file of the project by its URI. The ID of a Dart function outside lib/ (bin/, test/) is such a URI;
// a function in lib/ is named "package:...", and Go and Rust name no file.
type ProjectRoot string

// ProjectRootOf finds the root of src. The IR does not carry it: it is what is left of the URI of a function of the
// project when the file of that function's position, relative to the project, is taken off its end. Only its own file
// is tried: another file of the project can be a longer end of the URI (app/bin/a.dart in a project in a directory app).
// The shortest of what the functions give is the root, as a part at the top of the project can have the name of its
// library further down.
//
// The ID of a function in a part names the library's file, not the one of its position. When no function gives a root,
// every file that the positions name is tried against every URI, and the shortest that matches is taken.
func ProjectRootOf(src Source) ProjectRoot {
	hdr := src.Header()
	files := hdr.Files
	if files == nil {
		files = hdr.SourceFiles()
	}
	var at []NameAt
	for seq, n := 0, src.Len(); seq < n; seq++ {
		if head := src.Head(seq); !head.Gone && !head.Dep {
			at = append(at, NameAt{ID: string(head.ID), File: head.File})
		}
	}
	return ProjectRootAt(at, files)
}

// NameAt is the ID of a function and the file of a position in it.
type NameAt struct{ ID, File string }

// ProjectRootAt is ProjectRootOf for what has no IR: the functions that are named and the files of the positions.
func ProjectRootAt(functions []NameAt, files []string) ProjectRoot {
	relative := map[string]bool{}
	for _, f := range files {
		if f != "" && !filepath.IsAbs(f) {
			relative[filepath.ToSlash(f)] = true
		}
	}
	var uris []string
	var own ProjectRoot // the shortest that a function's own file gives
	seen := map[string]bool{}
	for _, f := range functions {
		uri, _, _ := strings.Cut(f.ID, "#")
		if !strings.HasPrefix(uri, "file:") {
			continue
		}
		if file := filepath.ToSlash(f.File); relative[file] {
			if r := shortestRoot([]string{uri}, map[string]bool{file: true}); r != "" && (own == "" || len(r) < len(own)) {
				own = r
			}
		}
		if !seen[uri] {
			seen[uri] = true
			uris = append(uris, uri)
		}
	}
	if own != "" {
		return own
	}
	if root := shortestRoot(uris, relative); root != "" {
		return root
	}
	// every library that is named by a URI has its functions in parts, so that no position names it: the directory of a
	// part, taken off the directory of the library, gives a root that is as independent of where the project is
	dirs := map[string]bool{}
	for f := range relative {
		if d := path.Dir(f); d != "." {
			dirs[d] = true
		}
	}
	libDirs := make([]string, len(uris))
	for i, uri := range uris {
		libDirs[i] = uri[:strings.LastIndexByte(uri, '/')+1]
	}
	if root := shortestRoot(libDirs, withSlash(dirs)); root != "" {
		return root
	}
	if len(libDirs) > 0 {
		return ProjectRoot(slices.Min(libDirs))
	}
	return ""
}

func withSlash(dirs map[string]bool) map[string]bool {
	out := map[string]bool{}
	for d := range dirs {
		out[d+"/"] = true
	}
	return out
}

// shortestRoot is the shortest of what is left of the URIs when a suffix that is one of names is taken off.
func shortestRoot(uris []string, names map[string]bool) ProjectRoot {
	root := ""
	for _, uri := range uris {
		// from the longest suffix of the URI to the shortest: the first that is a name gives the shortest root
		for i := strings.IndexByte(uri, '/'); i >= 0; {
			// a URI is percent-encoded, a position is not
			if name, err := url.PathUnescape(uri[i+1:]); err == nil && names[name] {
				if root == "" || i+1 < len(root) {
					root = uri[:i+1]
				}
				break
			}
			next := strings.IndexByte(uri[i+1:], '/')
			if next < 0 {
				break
			}
			i += 1 + next
		}
	}
	return ProjectRoot(root)
}

// Relative is name (a function ID, a symbol, the key of a field) without the directory of the project:
// "file:///dir/bin/a.dart#f" is "file:bin/a.dart#f". It is what goes into anything that must be the same wherever the
// project is: a fingerprint, a hash, an order. The IDs and symbols that are shown keep their URIs. A file outside the
// project keeps its absolute URI, as there is nothing to name it from: what is made of it depends on where it is.
func (r ProjectRoot) Relative(name string) string {
	if r == "" {
		return name
	}
	return strings.ReplaceAll(name, string(r), "file:")
}
