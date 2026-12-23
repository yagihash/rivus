package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/extractorhash"
)

// pathDartExtractor is rivus-dart of PATH, when it says that it was built from extractor/dart of this tree. Any other one (an installed
// release, which is older than the tree) would fail the tests for what the tree does not do: exe is then "" and why says what is there.
func pathDartExtractor(t *testing.T) (exe, why string) {
	t.Helper()
	found, err := exec.LookPath("rivus-dart")
	if err != nil {
		return "", "there is no rivus-dart on PATH"
	}
	want, err := extractorhash.Compute(langDart, filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), dartVersionTimeout)
	defer cancel()
	out, askErr := runExtractorVersion(ctx, []string{found, "--version"}, nil)
	if c := judgeExtractor(langDart, found, out, askErr, want); c.Match != matchYes {
		return "", "the rivus-dart on PATH (" + found + ") is not used, it is not built from extractor/dart of this tree (an old extractor on PATH?): " + c.Detail
	}
	return found, ""
}

func TestPathDartExtractorIsUsedOnlyWhenBuiltFromThisTree(t *testing.T) {
	want, err := extractorhash.Compute(langDart, filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	// a script that was just written can take many seconds to start the first time on a busy macOS, and a timeout is not what is checked here
	old := dartVersionTimeout
	t.Cleanup(func() { dartVersionTimeout = old })
	dartVersionTimeout = 2 * time.Minute
	for name, c := range map[string]struct {
		body   string
		reason string // "": the fake is used
	}{
		"this tree":      {`echo "rivus_dart rivus.ir/5 source=` + want + `"`, ""},
		"another source": {`echo "rivus_dart rivus.ir/3 source=` + strings.Repeat("0", 64) + `"`, "another source"},
		"no hash":        {`echo "rivus_dart rivus.ir/5 source=unknown"`, "without the hash"},
		"no --version":   {`echo "rivus_dart: unknown option $1" >&2; exit 2`, "unknown option --version"},
	} {
		t.Run(name, func(t *testing.T) {
			fake := fakeExtractor(t, "rivus-dart", c.body)
			t.Setenv("PATH", filepath.Dir(fake)+string(os.PathListSeparator)+os.Getenv("PATH"))
			exe, why := pathDartExtractor(t)
			if c.reason == "" {
				if exe != fake || why != "" {
					t.Errorf("exe %q, why %q, want %q and no reason", exe, why, fake)
				}
				return
			}
			if exe != "" || !strings.Contains(why, fake) || !strings.Contains(why, c.reason) {
				t.Errorf("exe %q, why %q, want none and a reason that names %q and says %q", exe, why, fake, c.reason)
			}
		})
	}
}
