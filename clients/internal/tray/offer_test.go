package tray

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOfferOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "offered")
	steps := []struct {
		version string
		want    bool
	}{
		{"v1.0.0", true},
		{"v1.0.0", false},
		{"v1.1.0", true},
		{"v1.1.0", false},
	}
	for i, s := range steps {
		if got := OfferOnce(path, s.version); got != s.want {
			t.Errorf("step %d (%s): got %v, want %v", i, s.version, got, s.want)
		}
	}
}

func TestOfferOnceUnwritable(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "file")
	if err := os.WriteFile(blocker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if OfferOnce(filepath.Join(blocker, "offered"), "v1.0.0") {
		t.Error("an offer although its record cannot be written")
	}
}
