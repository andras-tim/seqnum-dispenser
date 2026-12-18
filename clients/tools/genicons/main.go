// Command genicons renders the logo masters (assets/logo/*.svg) into the image files the apps use, which are
// committed: the tray and notification icons, the app icon of the Windows and macOS builds, and the web favicon.
//
//	genicons <repo root>         write the files
//	genicons -check <repo root>  fail when a committed file differs from what the masters give
//
// The renderer is pure Go, so the output is the same on every machine of one architecture.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// output is one generated file: a PNG of a master at a size, or (size 0) a copy of the master itself.
type output struct {
	path   string
	master string
	size   int
}

func outputs() []output {
	var outs []output
	for _, style := range []string{"template", "light", "error"} {
		for _, size := range []int{16, 20, 24, 32, 48, 64} {
			outs = append(outs, output{fmt.Sprintf("clients/internal/icon/png/%s-%d.png", style, size), style, size})
		}
	}
	for _, size := range []int{16, 32, 48, 64, 128, 256, 512, 1024} {
		outs = append(outs, output{fmt.Sprintf("clients/appicon/icon%d.png", size), "light", size})
	}
	static := "server/src/seqnum_dispenser/static/"
	return append(outs, output{static + "favicon.svg", "light", 0}, output{static + "favicon.png", "light", 32})
}

func render(svg []byte, size int) ([]byte, error) {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(svg), oksvg.StrictErrorMode)
	if err != nil {
		return nil, err
	}
	icon.SetTarget(0, 0, float64(size), float64(size))
	// SetTarget scales the paths, not the stroke widths
	scale := float64(size) / icon.ViewBox.W
	for i := range icon.SVGPaths {
		icon.SVGPaths[i].LineWidth *= scale
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	scanner := rasterx.NewScannerGV(size, size, img, img.Bounds())
	icon.Draw(rasterx.NewDasher(size, size, scanner), 1)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func run(root string, check bool) error {
	stale := 0
	for _, out := range outputs() {
		svg, err := os.ReadFile(filepath.Join(root, "assets/logo", out.master+".svg"))
		if err != nil {
			return err
		}
		data := svg
		if out.size > 0 {
			if data, err = render(svg, out.size); err != nil {
				return fmt.Errorf("%s.svg: %w", out.master, err)
			}
		}
		path := filepath.Join(root, out.path)
		if check {
			if have, err := os.ReadFile(path); err != nil || !bytes.Equal(have, data) {
				fmt.Fprintf(os.Stderr, "stale: %s\n", out.path)
				stale++
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return err
		}
	}
	if stale > 0 {
		return fmt.Errorf("%d icon files differ from assets/logo: run make icons", stale)
	}
	return nil
}

func main() {
	check := flag.Bool("check", false, "only compare the committed files with the masters")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: genicons [-check] <repo root>")
		os.Exit(2)
	}
	if err := run(flag.Arg(0), *check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
