package buildinfo

import (
	"strings"
	"testing"
)

func TestReadKeepsAStampedVersion(t *testing.T) {
	t.Parallel()

	if got := Read("v1.2.3").Version; got != "v1.2.3" {
		t.Errorf("Read(v1.2.3).Version = %q, want v1.2.3", got)
	}
}

func TestReadTreatsEmptyAsDev(t *testing.T) {
	t.Parallel()

	// A test binary has no module version to fall back to, so it stays dev.
	if got := Read("").Version; got != "dev" {
		t.Errorf(`Read("").Version = %q, want dev`, got)
	}
}

func TestStringShortensTheCommit(t *testing.T) {
	t.Parallel()

	s := Info{Version: "v1.0.0", Commit: "0123456789abcdef", Date: "2026-01-01T00:00:00Z"}.String()
	if !strings.Contains(s, "commit:   0123456789ab\n") {
		t.Errorf("String() = %q, want a 12-character commit", s)
	}
	if !strings.Contains(s, "version:  v1.0.0") {
		t.Errorf("String() = %q, want the version", s)
	}
}
