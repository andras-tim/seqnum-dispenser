package main

import (
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/andras-tim/seqnum-dispenser/clients/internal/icon"
)

var (
	symbolicOnce sync.Once
	symbolicPath string
)

// symbolicDir writes the symbolic icons into an icon theme directory of the user's cache, once a run, and returns
// it for the StatusNotifierItem IconThemePath ("" when it cannot be written: the tray then shows the pixmap). Each
// icon lies both in the directory itself (GNOME's AppIndicator extension) and in its hicolor tree (KDE Plasma).
func symbolicDir() string {
	symbolicOnce.Do(func() {
		cache, err := os.UserCacheDir()
		if err != nil {
			log.Printf("symbolic tray icon: %v", err)
			return
		}
		dir := filepath.Join(cache, "seqnum-tray", "icons")
		status := filepath.Join(dir, "hicolor", "scalable", "status")
		if err := os.MkdirAll(status, 0o755); err != nil {
			log.Printf("symbolic tray icon: %v", err)
			return
		}
		for _, dim := range []bool{false, true} {
			name, svg := icon.Symbolic(dim)
			for _, d := range []string{dir, status} {
				if err := os.WriteFile(filepath.Join(d, name+".svg"), svg, 0o644); err != nil {
					log.Printf("symbolic tray icon: %v", err)
					return
				}
			}
		}
		symbolicPath = dir
	})
	return symbolicPath
}
