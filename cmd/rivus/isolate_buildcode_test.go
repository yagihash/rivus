package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeCargoTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const (
	pkgToml  = "[package]\nname = \"a\"\nversion = \"0.1.0\"\n"
	lockNone = "version = 3\n\n[[package]]\nname = \"a\"\nversion = \"0.1.0\"\n"
	lockDep  = lockNone + "\n[[package]]\nname = \"dep\"\nversion = \"1.0.0\"\nsource = \"registry+https://github.com/rust-lang/crates.io-index\"\n"
)

// A project with no build script and no procedural macro (itself and its dependencies) does not run code that can leave a process behind.
func TestRunsBuildCode(t *testing.T) {
	cases := map[string]struct {
		project, home map[string]string
		want          bool
	}{
		"plain workspace":         {map[string]string{"Cargo.toml": "[workspace]\nmembers = [\"lib1\", \"app\"]\n", "lib1/Cargo.toml": pkgToml, "app/Cargo.toml": pkgToml, "Cargo.lock": lockNone}, nil, false},
		"member in nested target": {map[string]string{"Cargo.toml": "[workspace]\nmembers = [\"crates/target\"]\n", "crates/target/Cargo.toml": pkgToml, "crates/target/build.rs": "fn main(){}", "Cargo.lock": lockNone}, nil, true},
		"member in node_modules":  {map[string]string{"Cargo.toml": "[workspace]\nmembers = [\"node_modules/m\"]\n", "node_modules/m/Cargo.toml": pkgToml, "node_modules/m/build.rs": "fn main(){}", "Cargo.lock": lockNone}, nil, true},
		"build.rs":                {map[string]string{"Cargo.toml": pkgToml, "build.rs": "fn main(){}", "Cargo.lock": lockNone}, nil, true},
		"build = false":           {map[string]string{"Cargo.toml": pkgToml + "build = false\n", "build.rs": "fn main(){}", "Cargo.lock": lockNone}, nil, false},
		"named script":            {map[string]string{"Cargo.toml": pkgToml + "build = \"x.rs\"\n", "Cargo.lock": lockNone}, nil, true},
		"proc-macro":              {map[string]string{"Cargo.toml": pkgToml + "[lib]\nproc-macro = true\n", "Cargo.lock": lockNone}, nil, true},
		"proc_macro":              {map[string]string{"Cargo.toml": pkgToml + "[lib]\nproc_macro = true\n", "Cargo.lock": lockNone}, nil, true},
		".cargo/config":           {map[string]string{"Cargo.toml": pkgToml, ".cargo/config": "[build]\nrustc-wrapper = \"x\"\n", "Cargo.lock": lockNone}, nil, true},
		".cargo/config.toml":      {map[string]string{"Cargo.toml": pkgToml, "sub/.cargo/config.toml": "[build]\nrustc = \"x\"\n", "Cargo.lock": lockNone}, nil, true},
		"plain dep":               {map[string]string{"Cargo.toml": pkgToml, "Cargo.lock": lockDep}, map[string]string{"registry/src/idx/dep-1.0.0/Cargo.toml": pkgToml}, false},
		"dep with script":         {map[string]string{"Cargo.toml": pkgToml, "Cargo.lock": lockDep}, map[string]string{"registry/src/idx/dep-1.0.0/Cargo.toml": pkgToml, "registry/src/idx/dep-1.0.0/build.rs": ""}, true},
		"dep not found":           {map[string]string{"Cargo.toml": pkgToml, "Cargo.lock": lockDep}, nil, true},
	}
	for name, c := range cases {
		dir, home := t.TempDir(), t.TempDir()
		writeCargoTree(t, dir, c.project)
		writeCargoTree(t, home, c.home)
		if got := runsBuildCode(dir, home); got != c.want {
			t.Errorf("%s: runsBuildCode = %v, want %v", name, got, c.want)
		}
	}
}

// A member behind a symbolic link to a directory is not walked, so the link itself counts as code that runs.
func TestRunsBuildCodeSymlinkDir(t *testing.T) {
	dir, home, outside := t.TempDir(), t.TempDir(), t.TempDir()
	writeCargoTree(t, dir, map[string]string{"Cargo.toml": "[workspace]\nmembers = [\"lib1\"]\n", "Cargo.lock": lockNone})
	writeCargoTree(t, outside, map[string]string{"Cargo.toml": pkgToml, "build.rs": "fn main(){}"})
	if runsBuildCode(dir, home) {
		t.Fatal("no link yet: want false")
	}
	if err := os.Symlink(outside, filepath.Join(dir, "lib1")); err != nil {
		t.Fatal(err)
	}
	if !runsBuildCode(dir, home) {
		t.Error("link to a directory: want true")
	}
}

// A Cargo.toml that is a symbolic link to a file is read through the link.
func TestRunsBuildCodeSymlinkFile(t *testing.T) {
	dir, home, outside := t.TempDir(), t.TempDir(), t.TempDir()
	writeCargoTree(t, dir, map[string]string{"Cargo.lock": lockNone})
	writeCargoTree(t, outside, map[string]string{"Cargo.toml": pkgToml + "[lib]\nproc-macro = true\n"})
	if err := os.Symlink(filepath.Join(outside, "Cargo.toml"), filepath.Join(dir, "Cargo.toml")); err != nil {
		t.Fatal(err)
	}
	if !runsBuildCode(dir, home) {
		t.Error("Cargo.toml linked to a proc-macro manifest: want true")
	}
}

// cargo also reads the configuration of every directory above the project and of CARGO_HOME.
func TestRunsBuildCodeConfigOutside(t *testing.T) {
	// in: the file is made below a directory that holds the project (p/q) and the CARGO_HOME (home)
	for in, want := range map[string]bool{
		"":                          false,
		".cargo/config":             true,
		".cargo/config.toml":        true,
		"p/.cargo/config":           true,
		"p/.cargo/config.toml":      true,
		"home/config":               true,
		"home/config.toml":          true,
		"other/.cargo/config.toml":  false,
		"home/registry/config.toml": false,
	} {
		root := t.TempDir()
		writeCargoTree(t, root, map[string]string{"p/q/Cargo.toml": pkgToml, "p/q/Cargo.lock": lockNone})
		if in != "" {
			writeCargoTree(t, root, map[string]string{in: "[build]\nrustc-wrapper = \"x\"\n"})
		}
		if got := runsBuildCode(filepath.Join(root, "p", "q"), filepath.Join(root, "home")); got != want {
			t.Errorf("%q: runsBuildCode = %v, want %v", in, got, want)
		}
	}
}

// A project named by a symbolic link is judged as the directory it leads to, with the directories above that one.
func TestRunsBuildCodeSymlinkProject(t *testing.T) {
	root, home, links := t.TempDir(), t.TempDir(), t.TempDir()
	writeCargoTree(t, root, map[string]string{"w/p/Cargo.toml": pkgToml, "w/p/Cargo.lock": lockNone})
	link := filepath.Join(links, "p")
	if err := os.Symlink(filepath.Join(root, "w", "p"), link); err != nil {
		t.Fatal(err)
	}
	if runsBuildCode(link, home) {
		t.Error("link to a plain project: want false")
	}
	writeCargoTree(t, root, map[string]string{".cargo/config.toml": ""})
	if !runsBuildCode(link, home) {
		t.Error("a configuration above the target of the link: want true")
	}
	if !runsBuildCode(filepath.Join(links, "none"), home) {
		t.Error("a dir that cannot be resolved: want true")
	}

	// a relative dir in a working directory that is reached through a linked parent: $PWD keeps the link
	linked := filepath.Join(links, "w")
	if err := os.Symlink(filepath.Join(root, "w"), linked); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(linked, "p"))
	if !runsBuildCode(".", home) {
		t.Error("relative dir through a linked parent, a configuration above the real one: want true")
	}
}
