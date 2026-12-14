package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// A Cargo.lock of the crates here follows from their manifests alone (path dependencies only, `--offline`), so a crate whose manifest closure is the
// same as one already locked in this run gets a copy of that lock instead of another cargo process (it was 2 per fixture).
var (
	lockMu    sync.Mutex
	lockCache = map[string][]byte{}
	// lockHits and lockMisses count, for this process, the crates that got a copy and those that ran cargo (read under lockMu).
	lockHits, lockMisses int
)

var manifestPathDep = regexp.MustCompile(`path\s*=\s*"([^"]+)"`)

// manifestDepPaths returns the crates that the manifest reaches by a path: the `path = "..."` of the dependency tables ([dependencies], [dev-dependencies],
// [build-dependencies], their [target.*.] and [workspace.] forms and the [dependencies.<name>] table of one dependency) and the `members` of [workspace]
// (a workspace's lock holds its members, so a manifest that names them is not the same as another that names other ones). The `path` of [[bin]] and [lib] is a
// source file of the crate, not another crate, so it is left out. ok is false when a member is a glob: the key cannot say which crates it takes in.
func manifestDepPaths(manifest []byte) (paths []string, ok bool) {
	ok = true
	inDeps, inWorkspace, inMembers := false, false, false
	quoted := regexp.MustCompile(`"([^"]+)"`)
	for _, line := range strings.Split(string(manifest), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "[") && !inMembers {
			inDeps, inWorkspace = false, false
			if !strings.HasPrefix(t, "[[") {
				name := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(t, "["), "]"))
				inWorkspace = name == "workspace"
				for _, part := range strings.Split(name, ".") {
					switch strings.Trim(strings.TrimSpace(part), `"`) {
					case "dependencies", "dev-dependencies", "build-dependencies":
						inDeps = true
					}
				}
			}
			continue
		}
		if inWorkspace && (inMembers || strings.HasPrefix(t, "members")) {
			inMembers = !strings.Contains(t, "]")
			if i := strings.Index(t, "="); i >= 0 && !strings.HasPrefix(t, "\"") {
				t = t[i+1:]
			}
			for _, m := range quoted.FindAllStringSubmatch(t, -1) {
				if strings.ContainsAny(m[1], "*?[") {
					ok = false
				}
				paths = append(paths, m[1])
			}
			continue
		}
		if inDeps {
			for _, m := range manifestPathDep.FindAllStringSubmatch(t, -1) {
				paths = append(paths, m[1])
			}
		}
	}
	return paths, ok
}

// logLockCacheStats says how often the cache gave a lock and how often cargo had to run (nothing when no lock was asked for).
func logLockCacheStats(w io.Writer) {
	lockMu.Lock()
	h, m := lockHits, lockMisses
	lockMu.Unlock()
	if h+m > 0 {
		fmt.Fprintf(w, "benchcmp: Cargo.lock cache: %d hit, %d miss\n", h, m)
	}
}

// manifestClosureKey hashes the Cargo.toml of dir and of every crate that it reaches through `path = "..."` (transitively). "" when a manifest cannot be read:
// the lock is then made by cargo as before.
func manifestClosureKey(dir string) string {
	h := sha256.New()
	seen := map[string]bool{}
	var walk func(d string) bool
	walk = func(d string) bool {
		d = filepath.Clean(d)
		if seen[d] {
			return true
		}
		seen[d] = true
		b, err := os.ReadFile(filepath.Join(d, "Cargo.toml"))
		if err != nil {
			return false
		}
		h.Write([]byte{0})
		h.Write(b)
		paths, ok := manifestDepPaths(b)
		if !ok {
			return false
		}
		for _, p := range paths {
			if !walk(filepath.Join(d, p)) {
				return false
			}
		}
		return true
	}
	if !walk(dir) {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

// cachedRustLockfile makes the Cargo.lock of dir with runCargo unless the crate has the same manifest closure as one locked before.
func cachedRustLockfile(dir string, runCargo func(string) error) error {
	key := manifestClosureKey(dir)
	lock := filepath.Join(dir, "Cargo.lock")
	if key != "" {
		lockMu.Lock()
		b, ok := lockCache[key]
		if ok {
			lockHits++
		}
		lockMu.Unlock()
		if ok {
			return os.WriteFile(lock, b, 0o644)
		}
	}
	lockMu.Lock()
	lockMisses++
	lockMu.Unlock()
	if err := runCargo(dir); err != nil {
		return err
	}
	if key != "" {
		if b, err := os.ReadFile(lock); err == nil {
			lockMu.Lock()
			lockCache[key] = b
			lockMu.Unlock()
		}
	}
	return nil
}
