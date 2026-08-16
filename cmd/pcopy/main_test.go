package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/devlabs/pcopy/internal/copytree"
)

func TestRunVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--version"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	if strings.TrimSpace(stdout.String()) != "dev" {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunRequiresSourceAndDestination(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, strings.NewReader(""), &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d", code)
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Fatalf("stderr does not contain usage: %q", stderr.String())
	}
}

func TestFormatBytes(t *testing.T) {
	for _, test := range []struct {
		value int64
		want  string
	}{{999, "999 B"}, {1000, "1.0 KB"}, {1_500_000, "1.5 MB"}} {
		if got := formatBytes(test.value); got != test.want {
			t.Errorf("formatBytes(%d) = %q, want %q", test.value, got, test.want)
		}
	}
}

func TestProgressLineShowsUsefulDetails(t *testing.T) {
	reporter := newProgressReporter(&bytes.Buffer{}, false)
	line := reporter.line(copytree.Progress{
		Current: "src/main.go", Files: 3, TotalFiles: 4,
		Bytes: 1500, TotalBytes: 2000,
	}, 75, time.Second)
	for _, want := range []string{"75%", "3/4 files", "1.5 KB/2.0 KB", "1.5 KB/s", "src/main.go"} {
		if !strings.Contains(line, want) {
			t.Errorf("progress line %q does not contain %q", line, want)
		}
	}
}

func TestFormatDuration(t *testing.T) {
	if got := formatDuration(2450 * time.Millisecond); got != "2.5s" {
		t.Fatalf("formatDuration = %q", got)
	}
}
