//go:build !windows && !(darwin && cgo)

package platform

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
)

// A development fallback (Linux desktops): notify-send and wl-copy / xclip when present.

func initPlatform(string) error { return nil }

func notify(title, body string) error {
	if _, err := exec.LookPath("notify-send"); err != nil {
		return errors.New("no notify-send")
	}
	return exec.Command("notify-send", title, body).Run()
}

func copyText(text string) error {
	for _, cmd := range [][]string{{"wl-copy"}, {"xclip", "-selection", "clipboard"}} {
		if _, err := exec.LookPath(cmd[0]); err != nil {
			continue
		}
		c := exec.Command(cmd[0], cmd[1:]...)
		c.Stdin = strings.NewReader(text)
		return c.Run()
	}
	return errors.New("no clipboard tool (wl-copy, xclip)")
}

func openURL(url string) error {
	return exec.Command("xdg-open", url).Start()
}

func osVersion() string {
	return runtime.GOOS
}
