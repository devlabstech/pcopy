package copytree

import (
	"bufio"
	"fmt"
	"io"
	"path"
	"strings"
)

var defaultPatterns = []string{
	".git/", ".hg/", ".svn/",
	"node_modules/", "bower_components/",
	"venv/", ".venv/", "env/", ".env/", "__pycache__/", ".pytest_cache/", ".mypy_cache/", ".ruff_cache/",
	"target/", "bin/", "dist/", "build/", "out/", "coverage/", ".coverage/", ".next/", ".nuxt/", ".turbo/", ".cache/",
	"vendor/", "Pods/", "DerivedData/",
	"*.pyc", "*.pyo", "*.class", "*.o", "*.obj", "*.log", ".DS_Store", "Thumbs.db",
	".env", ".env.*", "*.pem", "*.key",
}

type pattern struct {
	value   string
	dirOnly bool
	path    bool
}

type matcher struct {
	patterns []pattern
}

func newMatcher(patterns []string) (*matcher, error) {
	m := &matcher{}
	for _, raw := range patterns {
		raw = strings.TrimSpace(strings.ReplaceAll(raw, "\\", "/"))
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		dirOnly := strings.HasSuffix(raw, "/")
		raw = strings.Trim(raw, "/")
		if raw == "" {
			continue
		}
		if _, err := path.Match(raw, raw); err != nil {
			return nil, fmt.Errorf("invalid exclusion %q: %w", raw, err)
		}
		m.patterns = append(m.patterns, pattern{value: raw, dirOnly: dirOnly, path: strings.Contains(raw, "/")})
	}
	return m, nil
}

func patternsFromReader(reader io.Reader) ([]string, error) {
	var patterns []string
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		patterns = append(patterns, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read ignore file: %w", err)
	}
	return patterns, nil
}

func (m *matcher) ignored(relative string, isDir bool) bool {
	relative = strings.Trim(strings.ReplaceAll(relative, "\\", "/"), "/")
	parts := strings.Split(relative, "/")
	for _, candidate := range m.patterns {
		if candidate.dirOnly && !isDir {
			continue
		}
		if candidate.path {
			if matched, _ := path.Match(candidate.value, relative); matched {
				return true
			}
			continue
		}
		for _, part := range parts {
			if matched, _ := path.Match(candidate.value, part); matched {
				return true
			}
		}
	}
	return false
}
