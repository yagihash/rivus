package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"sync"
)

// A Cargo.lock of the crates here follows from their manifests alone (path dependencies only, `--offline`), so a crate whose manifest closure is the
// same as one already locked in this run gets a copy of that lock instead of another cargo process (it was 2 per fixture).
var (
	lockMu    sync.Mutex
	lockCache = map[string][]byte{}
)

var manifestPathDep = regexp.MustCompile(`path\s*=\s*"([^"]+)"`)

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
		for _, m := range manifestPathDep.FindAllSubmatch(b, -1) {
			if !walk(filepath.Join(d, string(m[1]))) {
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
		lockMu.Unlock()
		if ok {
			return os.WriteFile(lock, b, 0o644)
		}
	}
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
