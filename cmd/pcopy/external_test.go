package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/devlabs/pcopy/internal/externaldrive"
)

func TestSelectExternalDestination(t *testing.T) {
	original := discoverExternalDrives
	t.Cleanup(func() { discoverExternalDrives = original })
	discoverExternalDrives = func() ([]externaldrive.Drive, error) {
		return []externaldrive.Drive{
			{Name: "Backup", Path: filepath.Join(string(filepath.Separator), "Volumes", "Backup"), FreeBytes: 80_000_000_000, TotalBytes: 100_000_000_000},
			{Name: "Portable", Path: filepath.Join(string(filepath.Separator), "Volumes", "Portable")},
		}, nil
	}

	var output bytes.Buffer
	destination, err := selectExternalDestination("/work/my-project", strings.NewReader("1\nsnapshots/v1\n"), &output)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(string(filepath.Separator), "Volumes", "Backup", "snapshots", "v1")
	if destination != want {
		t.Fatalf("destination = %q, want %q", destination, want)
	}
	for _, detail := range []string{"Backup", "80.0 GB free of 100.0 GB", "Destination:"} {
		if !strings.Contains(output.String(), detail) {
			t.Errorf("output %q does not contain %q", output.String(), detail)
		}
	}
}

func TestSelectExternalDestinationUsesProjectName(t *testing.T) {
	original := discoverExternalDrives
	t.Cleanup(func() { discoverExternalDrives = original })
	discoverExternalDrives = func() ([]externaldrive.Drive, error) {
		return []externaldrive.Drive{{Name: "Drive", Path: "/media/drive"}}, nil
	}

	destination, err := selectExternalDestination("/work/project", strings.NewReader("1\n\n"), &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if destination != filepath.Join("/media/drive", "project") {
		t.Fatalf("unexpected destination: %q", destination)
	}
}

func TestSelectExternalDestinationResolvesDotProjectName(t *testing.T) {
	original := discoverExternalDrives
	t.Cleanup(func() { discoverExternalDrives = original })
	discoverExternalDrives = func() ([]externaldrive.Drive, error) {
		return []externaldrive.Drive{{Name: "Drive", Path: "/media/drive"}}, nil
	}

	destination, err := selectExternalDestination(".", strings.NewReader("1\n\n"), &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join("/media/drive", filepath.Base(workingDirectory))
	if destination != want {
		t.Fatalf("destination = %q, want %q", destination, want)
	}
}

func TestSelectExternalDestinationRejectsEscape(t *testing.T) {
	original := discoverExternalDrives
	t.Cleanup(func() { discoverExternalDrives = original })
	discoverExternalDrives = func() ([]externaldrive.Drive, error) {
		return []externaldrive.Drive{{Name: "Drive", Path: "/media/drive"}}, nil
	}

	if _, err := selectExternalDestination("project", strings.NewReader("1\n../outside\n"), &bytes.Buffer{}); err == nil {
		t.Fatal("expected traversal error")
	}
}

func TestSelectExternalDestinationRejectsSymlinkEscape(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges")
	}
	original := discoverExternalDrives
	t.Cleanup(func() { discoverExternalDrives = original })
	root := t.TempDir()
	drive := filepath.Join(root, "drive")
	outside := filepath.Join(root, "outside")
	if err := os.MkdirAll(drive, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(drive, "escape")); err != nil {
		t.Fatal(err)
	}
	discoverExternalDrives = func() ([]externaldrive.Drive, error) {
		return []externaldrive.Drive{{Name: "Drive", Path: drive}}, nil
	}

	if _, err := selectExternalDestination("project", strings.NewReader("1\nescape/project\n"), &bytes.Buffer{}); err == nil {
		t.Fatal("expected symlink escape error")
	}
}

func TestRunExternalMode(t *testing.T) {
	original := discoverExternalDrives
	t.Cleanup(func() { discoverExternalDrives = original })
	root := t.TempDir()
	source := filepath.Join(root, "source")
	drive := filepath.Join(root, "drive")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "file.txt"), []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}
	discoverExternalDrives = func() ([]externaldrive.Drive, error) {
		return []externaldrive.Drive{{Name: "Test Drive", Path: drive}}, nil
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--external", source}, strings.NewReader("1\nbackup\n"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	data, err := os.ReadFile(filepath.Join(drive, "backup", "file.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "content" {
		t.Fatalf("copied contents = %q", data)
	}
}
