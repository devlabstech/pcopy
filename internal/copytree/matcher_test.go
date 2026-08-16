package copytree

import (
	"strings"
	"testing"
)

func TestMatcher(t *testing.T) {
	m, err := newMatcher([]string{"node_modules/", "*.log", "docs/private/*", "# comment", ""})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		path  string
		dir   bool
		match bool
	}{
		{"node_modules", true, true},
		{"web/node_modules", true, true},
		{"server.log", false, true},
		{"tmp/server.log", false, true},
		{"docs/private/notes.md", false, true},
		{"docs/public/notes.md", false, false},
		{"node_modules.txt", false, false},
	}
	for _, test := range tests {
		if got := m.ignored(test.path, test.dir); got != test.match {
			t.Errorf("ignored(%q, %v) = %v, want %v", test.path, test.dir, got, test.match)
		}
	}
}

func TestPatternsFromReader(t *testing.T) {
	patterns, err := patternsFromReader(strings.NewReader("dist/\n*.tmp\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(patterns) != 2 || patterns[0] != "dist/" || patterns[1] != "*.tmp" {
		t.Fatalf("unexpected patterns: %#v", patterns)
	}
}

func TestInvalidPattern(t *testing.T) {
	if _, err := newMatcher([]string{"["}); err == nil {
		t.Fatal("expected invalid pattern error")
	}
}
