package tray

import (
	"os"
	"path/filepath"
	"strings"
)

// OfferOnce reports whether a one-time offer is due for this version, and records it, so it comes again only with
// the next version. The file holds the last version it was made for; a file that cannot be written makes no offer,
// so the user is never asked at every start.
func OfferOnce(path, version string) bool {
	if last, err := os.ReadFile(path); err == nil && strings.TrimSpace(string(last)) == version {
		return false
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false
	}
	return os.WriteFile(path, []byte(version+"\n"), 0o644) == nil
}
