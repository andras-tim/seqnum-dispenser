// Command genicons writes the app icon as PNG files (icon16.png ... icon1024.png) into a directory, for the
// Windows resources and the macOS .icns, which need image files.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/andras-tim/seqnum-dispenser/clients/internal/icon"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: genicons <dir>")
		os.Exit(2)
	}
	dir := os.Args[1]
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, size := range []int{16, 32, 48, 64, 128, 256, 512, 1024} {
		path := filepath.Join(dir, fmt.Sprintf("icon%d.png", size))
		if err := os.WriteFile(path, icon.PNG(size, icon.Light), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
