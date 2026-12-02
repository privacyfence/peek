package version

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestString(t *testing.T) {
	got := String()
	for _, part := range []string{Version, Commit, BuildDate} {
		if !strings.Contains(got, part) {
			t.Fatalf("String() = %q, missing %q", got, part)
		}
	}
}

func TestVersionFileFormat(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+\n$`).Match(b) {
		t.Fatalf("VERSION = %q, want one line MAJOR.MINOR.PATCH", b)
	}
}

func TestDefaultVersionIsDev(t *testing.T) {
	if Version != "dev" {
		t.Fatalf("Version = %q, want %q: the release version is injected with -ldflags, never set as a default", Version, "dev")
	}
}

func TestVersionFileMatchesChangelog(t *testing.T) {
	v, err := os.ReadFile(filepath.Join("..", "..", "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := os.ReadFile(filepath.Join("..", "..", "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^## \[([0-9]+\.[0-9]+\.[0-9]+)\]`).FindSubmatch(c)
	if m == nil {
		t.Fatal("CHANGELOG.md has no released version heading")
	}
	if got, want := strings.TrimSpace(string(v)), string(m[1]); got != want {
		t.Fatalf("VERSION = %q, newest CHANGELOG.md heading = %q: the release pull request bumps both together", got, want)
	}
}
