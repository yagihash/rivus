package fingerprint

import (
	"strconv"
	"strings"
	"testing"
)

func TestHasherEqualsHash(t *testing.T) {
	long := strings.Repeat("x", 700)
	var parts []string
	x := NewHasher()
	check := func() {
		t.Helper()
		if got, want := x.Sum(), Hash(parts...); got != want {
			t.Fatalf("Hasher %s, Hash %s", got, want)
		}
	}
	add := func(p string) { parts = append(parts, p); x.Add(p) }
	check() // no parts
	x = NewHasher()
	parts = nil
	add("out")
	add("")
	x.AddInt(-12)
	parts = append(parts, "-12")
	x.AddBool(true)
	parts = append(parts, strconv.FormatBool(true))
	x.AddJoined([]string{"a", "b"}, ",")
	parts = append(parts, "a,b")
	x.AddJoined(nil, ",")
	parts = append(parts, "")
	add(long)
	for i := 0; i < 200; i++ {
		x.AddInt(i)
		parts = append(parts, strconv.Itoa(i))
	}
	check()
}
