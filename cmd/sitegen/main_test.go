package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	return root
}

func TestBuildWritesTheSiteAndHEADToBuildTxt(t *testing.T) {
	repoRoot(t)
	out := t.TempDir()
	if rc := run([]string{"--out", out, "--date", "2026-12-23"}); rc != 0 {
		t.Fatalf("rc %d", rc)
	}
	b, err := os.ReadFile(filepath.Join(out, "build.txt"))
	if err != nil || len(strings.TrimSpace(string(b))) != 40 {
		t.Errorf("build.txt %q %v", b, err)
	}
	if rc := run([]string{"--out", t.TempDir(), "--commit", strings.Repeat("b", 40), "--date", "2026-12-23"}); rc != 0 {
		t.Errorf("explicit commit rc %d", rc)
	}
}

func TestUsageAndBadInputExitNonZero(t *testing.T) {
	repoRoot(t)
	t.Setenv("RELEASE_DATE", "")
	if rc := run([]string{"--date", "12/23/2026", "--out", t.TempDir()}); rc != 2 {
		t.Errorf("bad date rc %d, want 2", rc)
	}
	if rc := run([]string{"--nope"}); rc != 2 {
		t.Errorf("bad flag rc %d, want 2", rc)
	}
	if rc := run([]string{"--out", t.TempDir(), "--commit", "nope", "--date", "2026-12-23"}); rc != 1 {
		t.Errorf("bad commit rc %d, want 1", rc)
	}
	if rc := run([]string{"--root", t.TempDir(), "--out", t.TempDir(), "--date", "2026-12-23"}); rc != 1 {
		t.Errorf("not a repo rc %d, want 1", rc)
	}
	if rc := run([]string{"schedule", "2026/12/23"}); rc != 2 {
		t.Errorf("schedule bad date rc %d, want 2", rc)
	}
	if rc := run([]string{"tokens"}); rc != 2 {
		t.Errorf("tokens usage rc %d, want 2", rc)
	}
}

func TestScheduleRuns(t *testing.T) {
	repoRoot(t)
	if rc := run([]string{"schedule", "2026-12-23"}); rc != 0 {
		t.Errorf("rc %d", rc)
	}
	t.Chdir(t.TempDir())
	os.MkdirAll("src/content/writing", 0o755)
	os.WriteFile("src/content/writing/x.md", []byte("no frontmatter"), 0o644)
	if rc := run([]string{"schedule", "2026-12-23"}); rc != 1 {
		t.Errorf("bad post rc %d, want 1", rc)
	}
}

func TestTokensCheckPassesOnTheSameSetAndFailsOnADifferentOne(t *testing.T) {
	root := repoRoot(t)
	vendored := filepath.Join(root, "tokens/phosphene.tokens.json")
	if rc := run([]string{"tokens", "--check", vendored}); rc != 0 {
		t.Errorf("same set rc %d", rc)
	}
	b, _ := os.ReadFile(vendored)
	other := filepath.Join(t.TempDir(), "up.json")
	os.WriteFile(other, []byte(strings.Replace(string(b), "#36d2e6", "#000000", 1)), 0o644)
	if rc := run([]string{"tokens", "--check", other}); rc != 1 {
		t.Errorf("different set rc %d, want 1", rc)
	}
	if rc := run([]string{"tokens", "--check", filepath.Join(t.TempDir(), "missing.json")}); rc != 2 {
		t.Errorf("missing upstream rc %d, want 2", rc)
	}
}

func TestNoArgumentsBuildsAndScheduleDefaultsToToday(t *testing.T) {
	repoRoot(t)
	t.Setenv("RELEASE_DATE", "2026-12-23")
	if rc := run([]string{"schedule"}); rc != 0 {
		t.Errorf("schedule with no date rc %d", rc)
	}
	// With no arguments it builds ./build in the working directory; outside a git checkout that fails on HEAD.
	t.Chdir(t.TempDir())
	if rc := run(nil); rc != 1 {
		t.Errorf("no-argument build outside a repo rc %d, want 1", rc)
	}
}
