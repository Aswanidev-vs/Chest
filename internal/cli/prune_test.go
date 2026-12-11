package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Aswanidev-vs/chest/internal/history"
)

func runPruneCommand(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	cmd := newPruneCmd()
	var buf strings.Builder
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetArgs(args)
	err := cmd.Execute()
	return buf.String(), err
}

func writeOldMedia(t *testing.T, root, name, content string) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-72 * time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPruneFlagsAndManTopic(t *testing.T) {
	cmd := newPruneCmd()
	for _, name := range []string{"types", "older-than", "zero-byte", "except", "quarantine", "delete", "yes"} {
		if cmd.Flags().Lookup(name) == nil {
			t.Errorf("prune is missing --%s", name)
		}
	}
	if fl := cmd.Flags().Lookup("yes"); fl == nil || fl.Shorthand != "y" {
		t.Errorf("--yes missing or shorthand changed: %+v", fl)
	}
	if _, ok := manTopics["prune"]; !ok {
		t.Error("prune has no man topic")
	}
}

func TestPrunePreviewWarnsAndDoesNothing(t *testing.T) {
	root := t.TempDir()
	mp4 := writeOldMedia(t, root, "old.mp4", "fake video")
	pdf := writeOldMedia(t, root, "old.pdf", "fake document")

	out, err := runPruneCommand(t, "y\n", root, "--older-than", "1d")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "⚠ PRUNE") {
		t.Errorf("no warning in output:\n%s", out)
	}
	if !strings.Contains(out, "PREVIEW") || !strings.Contains(out, "No action requested") {
		t.Errorf("preview did not say it was read-only:\n%s", out)
	}
	if !strings.Contains(out, mp4) {
		t.Errorf("preview did not list the media file:\n%s", out)
	}
	if strings.Contains(out, pdf) {
		t.Errorf("preview listed a non-media file:\n%s", out)
	}
	for _, path := range []string{mp4, pdf} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("preview touched %s: %v", path, err)
		}
	}
}

func TestPruneRequiresASelector(t *testing.T) {
	_, err := runPruneCommand(t, "", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "--older-than") {
		t.Errorf("expected a selector error, got %v", err)
	}
}

func TestPruneQuarantinePromptsAndIsUndoable(t *testing.T) {
	home := checkpointTestHome(t)
	root := t.TempDir()
	stage := t.TempDir()
	mp4 := writeOldMedia(t, root, "old.mp4", "fake video")
	pdf := writeOldMedia(t, root, "keep.pdf", "fake document")

	// A plain "n" answer must abort without moving anything.
	out, err := runPruneCommand(t, "n\n", root, "--older-than", "1d", "--quarantine", stage)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Operation aborted.") {
		t.Errorf("declined run did not abort:\n%s", out)
	}
	if _, err := os.Stat(mp4); err != nil {
		t.Errorf("declined run moved the file: %v", err)
	}

	// Now confirm; only the media file moves and undo restores it.
	out, err = runPruneCommand(t, "y\n", root, "--older-than", "1d", "--quarantine", stage)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "⚠") || !strings.Contains(out, "Recorded as history #") {
		t.Errorf("confirmation did not warn and record history:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(stage, "old.mp4")); err != nil {
		t.Errorf("file was not quarantined: %v", err)
	}
	if _, err := os.Stat(pdf); err != nil {
		t.Errorf("non-media file was moved: %v", err)
	}

	mgr := history.NewManager(filepath.Join(home, ".chest", "history.json"))
	entries, err := mgr.List()
	if err != nil || len(entries) != 1 || len(entries[0].Operations) != 1 {
		t.Fatalf("expected one history entry with one move, got %v, %v", entries, err)
	}
	if _, _, err := mgr.Undo(0); err != nil {
		t.Fatalf("undo failed: %v", err)
	}
	if _, err := os.Stat(mp4); err != nil {
		t.Errorf("undo did not restore the file: %v", err)
	}
}

func TestPruneYesSkipsPromptButNeverDeleteGate(t *testing.T) {
	checkpointTestHome(t)
	root := t.TempDir()
	mp4 := writeOldMedia(t, root, "old.mp4", "fake video")

	// -y skips the y/N prompt, so an empty stdin still proceeds.
	out, err := runPruneCommand(t, "", root, "--older-than", "1d", "--quarantine", t.TempDir(), "-y")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Continue? [y/N]") {
		t.Errorf("-y still prompted:\n%s", out)
	}
	if !strings.Contains(out, "⚠ PRUNE") {
		t.Errorf("-y run did not warn:\n%s", out)
	}
	if _, err := os.Stat(mp4); err == nil {
		t.Error("quarantine did not move the file")
	}

	// -y must not authorize permanent deletion by itself.
	mp4 = writeOldMedia(t, root, "gone.mp4", "fake video")
	out, err = runPruneCommand(t, "n\n", root, "--older-than", "1d", "--delete", "-y")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Type DELETE to confirm") || !strings.Contains(out, "Operation aborted.") {
		t.Errorf("delete did not require a typed confirmation:\n%s", out)
	}
	if _, err := os.Stat(mp4); err != nil {
		t.Errorf("declined delete removed the file: %v", err)
	}

	out, err = runPruneCommand(t, "DELETE\n", root, "--older-than", "1d", "--delete", "-y")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Permanently deleted 1 file(s)") {
		t.Errorf("delete did not report success:\n%s", out)
	}
	if _, err := os.Stat(mp4); !os.IsNotExist(err) {
		t.Errorf("file was not deleted: %v", err)
	}
	entries, err := history.NewManager(filepath.Join(os.Getenv("USERPROFILE"), ".chest", "history.json")).List()
	if err != nil || len(entries) != 1 {
		t.Errorf("delete should not add an undo entry, got %v, %v", entries, err)
	}
}

func TestPruneRefusesProtectedPaths(t *testing.T) {
	system := "/etc"
	if runtime.GOOS == "windows" {
		system = os.Getenv("WINDIR")
		if system == "" {
			system = `C:\Windows`
		}
	}
	_, err := runPruneCommand(t, "", system, "--zero-byte")
	if err == nil || !strings.Contains(err.Error(), "access denied") {
		t.Errorf("expected a protected-path refusal, got %v", err)
	}
}

func TestPruneExceptSkipsDirectory(t *testing.T) {
	root := t.TempDir()
	skipped := writeOldMedia(t, filepath.Join(root, "Skip"), "skip.mp4", "fake video")
	kept := writeOldMedia(t, root, "keep.mp4", "fake video")

	out, err := runPruneCommand(t, "", root, "--older-than", "1d", "--except", "Skip")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, skipped) {
		t.Errorf("excluded file still listed:\n%s", out)
	}
	if !strings.Contains(out, kept) {
		t.Errorf("included file not listed:\n%s", out)
	}
}

func TestPruneAgeAndTypeParsing(t *testing.T) {
	for value, want := range map[string]time.Duration{
		"90d":  90 * 24 * time.Hour,
		"2w":   14 * 24 * time.Hour,
		"1y":   365 * 24 * time.Hour,
		"720h": 720 * time.Hour,
	} {
		got, err := parsePruneAge(value)
		if err != nil || got != want {
			t.Errorf("parsePruneAge(%q) = %v, %v; want %v", value, got, err, want)
		}
	}
	for _, bad := range []string{"", "0d", "abc", "-1d"} {
		if _, err := parsePruneAge(bad); err == nil {
			t.Errorf("parsePruneAge(%q) should fail", bad)
		}
	}
	types, err := parsePruneTypes([]string{"image,video"})
	if err != nil || !types["Image"] || !types["Video"] || types["Audio"] {
		t.Errorf("parsePruneTypes = %v, %v", types, err)
	}
	if _, err := parsePruneTypes([]string{"document"}); err == nil {
		t.Error("non-media type should fail")
	}
}
