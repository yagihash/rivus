package main

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// The directions of the combos are listed twice: comboDirs here and combo_dirs_all of scripts/ci/combo-dirs.sh (the shell scripts of CI cannot read the Go one).
// The two lists must be the same, in the same order, and -dir must take every one of them.
func TestComboDirsAgreeWithCIScript(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	out, err := exec.Command("bash", "-c", `source ../ci/combo-dirs.sh && combo_dirs_all`).Output()
	if err != nil {
		t.Fatalf("combo_dirs_all: %v", err)
	}
	got := strings.Fields(string(out))
	if !slices.Equal(got, comboDirs) {
		t.Errorf("combo_dirs_all of scripts/ci/combo-dirs.sh is %v, comboDirs is %v", got, comboDirs)
	}
	for _, d := range comboDirs {
		dirs, err := parseComboDirs(d)
		if err != nil || !slices.Equal(dirs, []string{d}) {
			t.Errorf("parseComboDirs(%q) = %v, %v", d, dirs, err)
		}
	}
	if dirs, err := parseComboDirs("both"); err != nil || dirs != nil {
		t.Errorf("parseComboDirs(both) = %v, %v", dirs, err)
	}
	if _, err := parseComboDirs("nope"); err == nil || !strings.Contains(err.Error(), "arg, ret, xmod, async, dyn, nest, try") {
		t.Errorf("parseComboDirs(nope) error = %v", err)
	}
}

func TestDirKeyNamesEveryDirectionButArg(t *testing.T) {
	for _, d := range comboDirs {
		want := "go:" + d
		if d == dirArg {
			want = "go"
		}
		if got := dirKey("go", d); got != want {
			t.Errorf("dirKey(go, %s) = %q, want %q", d, got, want)
		}
	}
}
