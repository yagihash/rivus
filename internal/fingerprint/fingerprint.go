// Package fingerprint defines the fingerprint keys of sites and findings and
// the hash used to compute them. See
package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"sort"
	"strconv"
	"strings"
)

// Keys. The suffix after @ is the version of the algorithm.
const (
	Structural = "structural@2" // identity: function + symbol + category + ordinal among those
	Content    = "content@2"    // identity: function + symbol + category + expression hash + ordinal among the same
	Expr       = "expr@1"       // change detection: normalized expression
	Body       = "body@1"       // change detection: normalized function body
	Path       = "path@1"       // change detection (findings): the call chain
)

// IDPrefix is prepended to the content fingerprint to form a site ID. The ID says what the site is (its function, symbol,
// category and expression), not where it stands in the function or the file, so a line that is added, a call that is
// removed or a rule that adds a site elsewhere does not give it another ID.
const IDPrefix = "s2:"

// Hash returns a short stable hash of the parts. The parts are separated
// unambiguously, so ("a","bc") and ("ab","c") hash differently.
func Hash(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)[:10])
}

// Hasher computes what Hash computes, part by part, without building the list of parts: Add(a); Add(b); Sum() is
// Hash(a, b). The parts go through one reused buffer, so a long list costs no allocation per part.
type Hasher struct {
	h   hash.Hash
	buf []byte
}

// NewHasher returns an empty Hasher.
func NewHasher() *Hasher { return &Hasher{h: sha256.New(), buf: make([]byte, 0, 512)} }

func (x *Hasher) flush() {
	if len(x.buf) > 384 {
		x.h.Write(x.buf)
		x.buf = x.buf[:0]
	}
}

// Add adds one part.
func (x *Hasher) Add(p string) {
	x.buf = append(x.buf, p...)
	x.buf = append(x.buf, 0)
	x.flush()
}

// AddInt adds the decimal text of n as one part.
func (x *Hasher) AddInt(n int) {
	x.buf = strconv.AppendInt(x.buf, int64(n), 10)
	x.buf = append(x.buf, 0)
	x.flush()
}

// AddBool adds "true" or "false" as one part.
func (x *Hasher) AddBool(b bool) {
	x.buf = strconv.AppendBool(x.buf, b)
	x.buf = append(x.buf, 0)
	x.flush()
}

// AddJoined adds strings.Join(ps, sep) as one part.
func (x *Hasher) AddJoined(ps []string, sep string) {
	for i, p := range ps {
		if i > 0 {
			x.buf = append(x.buf, sep...)
		}
		x.buf = append(x.buf, p...)
	}
	x.buf = append(x.buf, 0)
	x.flush()
}

// Sum returns the hash of the parts added.
func (x *Hasher) Sum() string {
	x.h.Write(x.buf)
	x.buf = x.buf[:0]
	return hex.EncodeToString(x.h.Sum(nil)[:10])
}

// Combine merges two fingerprint maps key by key, as done for findings:
// Combined[k] = Hash(a[k], b[k]) for every key present in both.
func Combine(a, b map[string]string) map[string]string {
	out := map[string]string{}
	for k, av := range a {
		if bv, ok := b[k]; ok {
			out[k] = Hash(av, bv)
		}
	}
	return out
}

// SortedKeys returns the keys of m in order.
func SortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Join is a convenience for hashing a sequence of identifiers.
func Join(parts ...string) string { return strings.Join(parts, "|") }
