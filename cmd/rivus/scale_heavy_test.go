package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The fixed cases of the heavy shapes (testdata/scale-heavy; internal/testutil/goscalegen and dartscalegen write them, at
// any size, for the scale watch: scripts/scalecmp/shapes-heavy*.json). At this size they are small: what is checked is that the
// flow is found where the value really is, and only there, so that a number measured on the same shape at a bigger size is a number of
// a shape that is analysed right. Half of the handlers of the two shapes with wrappers send the request to a sink, and the other half do not;
// every caller of the wide object reads one field that holds the source and one that does not.
var scaleHeavyFindings = map[string]int{"widemodel": 10, "wrapchain": 5, "stackedwide": 5}

func TestScaleHeavyGo(t *testing.T) {
	for shape, want := range scaleHeavyFindings {
		t.Run(shape, func(t *testing.T) {
			t.Parallel()
			dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "scale-heavy", "go", shape))
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(binary, "analyze", "-workers", "1", "-no-deps", "-lang", "go", "-rules", "rules.yaml", "./...")
			cmd.Dir = dir
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("analyze: %v", err)
			}
			var rep report.Report
			if err := json.Unmarshal(out, &rep); err != nil {
				t.Fatal(err)
			}
			if len(rep.Findings) != want {
				t.Errorf("%d findings, want %d", len(rep.Findings), want)
			}
			checkCuratedReport(t, dir, out, ".go")
		})
	}
}

// packageConfig is what `dart pub get` writes for the package of the fixed cases (it has no dependency); .dart_tool/ is not in git.
const scaleHeavyPackageConfig = `{"configVersion": 2, "packages": [{"name": "scalegen", "rootUri": "../", "packageUri": "lib/", "languageVersion": "3.0"}]}` + "\n"

func TestScaleHeavyDart(t *testing.T) {
	// RIVUS_DART is the dart command of CI; an extractor in RIVUS_DART_EXTRACTOR (or rivus-dart in PATH) is used as it is.
	extractor := os.Getenv("RIVUS_DART_EXTRACTOR")
	if dart := os.Getenv("RIVUS_DART"); extractor == "" && dart != "" {
		dir, err := filepath.Abs("../../extractor/dart")
		if err != nil {
			t.Fatal(err)
		}
		extractor = dart + " run " + filepath.Join(dir, "bin", "rivus_dart.dart")
	}
	if extractor == "" {
		if _, err := exec.LookPath("rivus-dart"); err != nil {
			skipOrFail(t, "RIVUS_DART")
		}
	}
	for shape, want := range scaleHeavyFindings {
		t.Run(shape, func(t *testing.T) {
			t.Parallel()
			src, err := filepath.Abs(filepath.Join("..", "..", "testdata", "scale-heavy", "dart", shape))
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(dir, ".dart_tool"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, ".dart_tool", "package_config.json"), []byte(scaleHeavyPackageConfig), 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(binary, "analyze", "-workers", "1", "-no-deps", "-lang", "dart", "-rules", "rules.yaml", "./...")
			cmd.Dir = dir
			if extractor != "" {
				cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+extractor)
			}
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("analyze: %v", err)
			}
			var rep report.Report
			if err := json.Unmarshal(out, &rep); err != nil {
				t.Fatal(err)
			}
			if len(rep.Findings) != want {
				t.Errorf("%d findings, want %d", len(rep.Findings), want)
			}
		})
	}
}
