package copytree

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCopyUsesDefaultsAndIgnoreFile(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	destination := filepath.Join(root, "destination")
	mustWrite(t, filepath.Join(source, "main.go"), "package main")
	mustWrite(t, filepath.Join(source, "node_modules", "package.js"), "generated")
	mustWrite(t, filepath.Join(source, "notes.tmp"), "temporary")
	mustWrite(t, filepath.Join(source, ".pcopyignore"), "*.tmp\n")

	stats, err := Copy(source, destination, Options{UseDefaults: true, IgnoreFile: ".pcopyignore"})
	if err != nil {
		t.Fatal(err)
	}
	if stats.Files != 2 || stats.Skipped != 2 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	assertContents(t, filepath.Join(destination, "main.go"), "package main")
	assertMissing(t, filepath.Join(destination, "node_modules"))
	assertMissing(t, filepath.Join(destination, "notes.tmp"))
}

func TestCopyDoesNotOverwriteByDefault(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	destination := filepath.Join(root, "destination")
	mustWrite(t, filepath.Join(source, "file.txt"), "new")
	mustWrite(t, filepath.Join(destination, "file.txt"), "old")

	stats, err := Copy(source, destination, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if stats.Skipped != 1 {
		t.Fatalf("expected one skipped file, got %+v", stats)
	}
	assertContents(t, filepath.Join(destination, "file.txt"), "old")

	if _, err := Copy(source, destination, Options{Overwrite: true}); err != nil {
		t.Fatal(err)
	}
	assertContents(t, filepath.Join(destination, "file.txt"), "new")
}

func TestDryRunMakesNoChanges(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	destination := filepath.Join(root, "destination")
	mustWrite(t, filepath.Join(source, "nested", "file.txt"), "content")

	stats, err := Copy(source, destination, Options{DryRun: true, Output: io.Discard})
	if err != nil {
		t.Fatal(err)
	}
	if stats.Files != 1 || stats.Directories != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	assertMissing(t, destination)
}

func TestProgressReportsMeasuredCompletion(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	destination := filepath.Join(root, "destination")
	mustWrite(t, filepath.Join(source, "one.txt"), "one")
	mustWrite(t, filepath.Join(source, "nested", "two.txt"), "second")

	var updates []Progress
	stats, err := Copy(source, destination, Options{
		Progress: func(progress Progress) { updates = append(updates, progress) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(updates) < 3 {
		t.Fatalf("expected initial and file updates, got %#v", updates)
	}
	first, last := updates[0], updates[len(updates)-1]
	if first.Files != 0 || first.TotalFiles != 2 || first.TotalBytes != 9 {
		t.Fatalf("unexpected initial progress: %+v", first)
	}
	if last.Files != 2 || last.Bytes != 9 || last.Current == "" {
		t.Fatalf("unexpected final progress: %+v", last)
	}
	if stats.Files != 2 || stats.Bytes != 9 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestProgressAdvancesForExistingFilesWithoutCountingThemAsCopied(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	destination := filepath.Join(root, "destination")
	mustWrite(t, filepath.Join(source, "file.txt"), "new")
	mustWrite(t, filepath.Join(destination, "file.txt"), "old")

	var last Progress
	stats, err := Copy(source, destination, Options{Progress: func(progress Progress) { last = progress }})
	if err != nil {
		t.Fatal(err)
	}
	if last.Files != 1 || last.TotalFiles != 1 || last.Skipped != 1 {
		t.Fatalf("unexpected progress: %+v", last)
	}
	if stats.Files != 0 || stats.Skipped != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestDestinationInsideSourceIsRejected(t *testing.T) {
	source := t.TempDir()
	_, err := Copy(source, filepath.Join(source, "backup"), Options{})
	if err == nil {
		t.Fatal("expected nested destination error")
	}
}

func TestCopySymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges")
	}
	root := t.TempDir()
	source := filepath.Join(root, "source")
	destination := filepath.Join(root, "destination")
	mustWrite(t, filepath.Join(source, "target.txt"), "target")
	if err := os.Symlink("target.txt", filepath.Join(source, "link.txt")); err != nil {
		t.Fatal(err)
	}

	if _, err := Copy(source, destination, Options{}); err != nil {
		t.Fatal(err)
	}
	target, err := os.Readlink(filepath.Join(destination, "link.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if target != "target.txt" {
		t.Fatalf("symlink target = %q", target)
	}
}

func mustWrite(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertContents(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("%s = %q, want %q", path, got, want)
	}
}

func assertMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be absent, got %v", path, err)
	}
}
