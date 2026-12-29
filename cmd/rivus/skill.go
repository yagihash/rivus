package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"
)

// `rivus skill check <SKILL.md>` says whether a skill installed with `gh skill install --pin` and this rivus may be used together. The rule is the one of
// `cage skill check` (ADR-056 of cage): the major and the minor of the tag of the skill (metadata.github-ref) and of this rivus (versionStamp) are the same;
// a patch that differs is allowed. The answer is one line on the standard output and the exit code.
const (
	exitSkillMismatch = 10 // the skill and this rivus do not go together
	exitSkillUnknown  = 11 // it cannot be told (the skill is not from a Release, or this rivus is not a build of a Release)
)

// skillResult is what `rivus skill check` returns for the answers that are not 0: the line was written already, so main does not write it again.
type skillResult struct {
	code int
	line string
}

func (e *skillResult) Error() string { return e.line }

const skillCheckUsage = `usage: rivus skill check SKILL.md

Say whether the skill (SKILL.md, installed with "gh skill install --pin") and this rivus go together.
The major and the minor of metadata.github-ref of the skill and of the version of this rivus must be the same; a different patch is allowed.
One line is written to the standard output.

Exit codes:
  0   yes: they go together
  10  no: the major or the minor differs
  11  cannot be told: the skill has no github-ref or it is not a version tag, or this rivus is not a build of a Release
  1   error: the file cannot be read or has no valid frontmatter
  2   usage error (not one argument)
`

func runSkillCheck(args []string) error {
	fs := newFlagSet("skill check", flag.ContinueOnError)
	sidesOf(fs).header = skillCheckUsage
	prepareFlags(fs, args)
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return &usageError{fmt.Errorf("skill check takes one argument: the path of a SKILL.md")}
	}
	return skillCheck(fs.Arg(0), versionStamp, os.Stdout)
}

// skillCheck is the check of the file at path against the version stamp of this rivus; it writes the line to w.
func skillCheck(path, stamp string, w interface{ Write([]byte) (int, error) }) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	ref, err := skillGithubRef(data)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	answer := func(code int, format string, a ...any) error {
		line := fmt.Sprintf(format, a...)
		fmt.Fprintln(terminalWriter{w}, line)
		if code == 0 {
			return nil
		}
		return &skillResult{code: code, line: line}
	}
	if ref == "" {
		return answer(exitSkillUnknown, "unknown: %s has no metadata.github-ref (the skill was not installed from a Release with gh skill install --pin)", path)
	}
	sv, ok := parseMajorMinor(ref)
	if !ok {
		return answer(exitSkillUnknown, "unknown: metadata.github-ref %q of the skill is not a version tag", ref)
	}
	if stamp == "" {
		return answer(exitSkillUnknown, "unknown: this rivus is not a build of a Release (no version), the skill is %s", ref)
	}
	rv, ok := parseMajorMinor(stamp)
	if !ok {
		return answer(exitSkillUnknown, "unknown: the version of this rivus %q is not a version", stamp)
	}
	if sv != rv {
		return answer(exitSkillMismatch, "mismatch: the skill is %s and rivus is %s (the major and the minor must be the same)", ref, strings.TrimPrefix(stamp, "v"))
	}
	return answer(0, "ok: the skill is %s and rivus is %s", ref, strings.TrimPrefix(stamp, "v"))
}

// skillGithubRef is metadata.github-ref of the frontmatter of a SKILL.md ("" when there is none).
func skillGithubRef(data []byte) (string, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return "", fmt.Errorf("no frontmatter (the file does not start with ---)")
	}
	var front string
	if i := strings.Index("\n"+rest, "\n---\n"); i >= 0 {
		front = ("\n" + rest)[:i]
	} else if r, ok := strings.CutSuffix(rest, "\n---"); ok {
		front = r
	} else {
		return "", fmt.Errorf("frontmatter is not closed (no ---)")
	}
	var doc struct {
		Metadata map[string]any `yaml:"metadata"`
	}
	if err := yaml.Unmarshal([]byte(front), &doc); err != nil {
		return "", fmt.Errorf("frontmatter is broken: %w", err)
	}
	v, ok := doc.Metadata["github-ref"]
	if !ok || v == nil {
		return "", nil
	}
	// A value that YAML does not read as a string (an unquoted 0.1, a list) is not a tag either: it is passed on as text, and skillCheck answers 11
	// ("not a version tag"), as for a string that is not a tag. It is not an error (1): the file is read, only the tag cannot be told.
	if s, ok := v.(string); ok {
		return s, nil
	}
	return fmt.Sprint(v), nil
}

// parseMajorMinor reads "v0.3.1", "refs/tags/v0.3.1" or "0.3.1-rc1" as [major, minor].
func parseMajorMinor(s string) ([2]int, bool) {
	s = strings.TrimPrefix(s, "refs/tags/")
	s = strings.TrimPrefix(s, "v")
	if i := strings.IndexAny(s, "-+"); i >= 0 {
		s = s[:i]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return [2]int{}, false
	}
	var out [2]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return [2]int{}, false
		}
		if i < 2 {
			out[i] = n
		}
	}
	return out, true
}
