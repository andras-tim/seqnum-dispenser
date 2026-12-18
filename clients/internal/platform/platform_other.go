//go:build !windows && !(darwin && cgo)

package platform

import (
	"errors"
	"os"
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

// POSIX order: LANGUAGE (a colon list), then LC_ALL, LC_MESSAGES, LANG.
func languages() []string {
	var tags []string
	if v := os.Getenv("LANGUAGE"); v != "" {
		tags = append(tags, strings.Split(v, ":")...)
	}
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(name); v != "" {
			tags = append(tags, v)
		}
	}
	return tags
}

func osVersion() string {
	return runtime.GOOS
}
