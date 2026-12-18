//go:build !windows && !(darwin && cgo)

package platform

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// A development fallback (Linux desktops): it uses the tools the session has, picked by the session type
// (Wayland or X11), and tries the next one when a tool fails.

func initPlatform(string) error { return nil }

// tool is a command line with the session it works in ("" = any).
type tool struct {
	session string
	args    []string
}

var notifyTools = []tool{
	{"", []string{"notify-send", "{title}", "{body}"}},
	{"", []string{"kdialog", "--title", "{title}", "--passivepopup", "{body}", "5"}},
	{"", []string{"zenity", "--notification", "--text", "{title}\n{body}"}},
}

var copyTools = []tool{
	{"wayland", []string{"wl-copy"}},
	{"x11", []string{"xclip", "-selection", "clipboard"}},
	{"x11", []string{"xsel", "--clipboard", "--input"}},
}

// sessionType is "wayland", "x11" or "" from the session's environment.
func sessionType(getenv func(string) string) string {
	switch {
	case getenv("WAYLAND_DISPLAY") != "":
		return "wayland"
	case getenv("DISPLAY") != "":
		return "x11"
	}
	return strings.ToLower(getenv("XDG_SESSION_TYPE"))
}

// usable is the tools of this session that are installed, in order.
func usable(tools []tool, session string, lookPath func(string) (string, error)) [][]string {
	var out [][]string
	for _, t := range tools {
		if t.session != "" && t.session != session {
			continue
		}
		if _, err := lookPath(t.args[0]); err == nil {
			out = append(out, t.args)
		}
	}
	return out
}

// run tries each usable tool until one succeeds; the error names what was tried.
func run(tools []tool, fill func(string) string, stdin string) error {
	session := sessionType(os.Getenv)
	cmds := usable(tools, session, exec.LookPath)
	if len(cmds) == 0 {
		names := make([]string, 0, len(tools))
		for _, t := range tools {
			names = append(names, t.args[0])
		}
		return fmt.Errorf("none of %s is installed for the %q session", strings.Join(names, ", "), session)
	}
	var errs []error
	for _, args := range cmds {
		filled := make([]string, len(args))
		for i, a := range args {
			filled[i] = fill(a)
		}
		c := exec.Command(filled[0], filled[1:]...)
		if stdin != "" {
			c.Stdin = strings.NewReader(stdin)
		}
		if err := c.Run(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", args[0], err))
			continue
		}
		return nil
	}
	return errors.Join(errs...)
}

func notify(title, body string) error {
	r := strings.NewReplacer("{title}", title, "{body}", body)
	return run(notifyTools, r.Replace, "")
}

func copyText(text string) error {
	return run(copyTools, func(s string) string { return s }, text)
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

// The POSIX LC_TIME format is reachable only through libc (cgo); the caller's own format is used.
func formatTime(time.Time) string { return "" }

func osVersion() string {
	return runtime.GOOS
}
