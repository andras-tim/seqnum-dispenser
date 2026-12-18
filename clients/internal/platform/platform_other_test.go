//go:build !windows && !(darwin && cgo)

package platform

import (
	"errors"
	"testing"
)

func env(vars map[string]string) func(string) string { return func(k string) string { return vars[k] } }

func TestSessionType(t *testing.T) {
	cases := map[string]map[string]string{
		"wayland": {"WAYLAND_DISPLAY": "wayland-0", "DISPLAY": ":0"}, // Xwayland too: Wayland wins
		"x11":     {"DISPLAY": ":0"},
		"tty":     {"XDG_SESSION_TYPE": "tty"},
		"":        {},
	}
	for want, vars := range cases {
		if got := sessionType(env(vars)); got != want {
			t.Errorf("%v: %q, want %q", vars, got, want)
		}
	}
}

func TestUsableCopyToolsFollowTheSession(t *testing.T) {
	installed := func(names ...string) func(string) (string, error) {
		return func(name string) (string, error) {
			for _, n := range names {
				if n == name {
					return "/usr/bin/" + name, nil
				}
			}
			return "", errors.New("not found")
		}
	}
	first := func(cmds [][]string) string {
		if len(cmds) == 0 {
			return ""
		}
		return cmds[0][0]
	}
	if got := first(usable(copyTools, "x11", installed("wl-copy", "xsel"))); got != "xsel" {
		t.Errorf("x11 with wl-copy and xsel: %q", got)
	}
	if got := first(usable(copyTools, "wayland", installed("wl-copy", "xclip"))); got != "wl-copy" {
		t.Errorf("wayland: %q", got)
	}
	if got := usable(copyTools, "x11", installed("wl-copy")); len(got) != 0 {
		t.Errorf("x11 with only wl-copy: %v", got)
	}
	if got := first(usable(notifyTools, "x11", installed("kdialog"))); got != "kdialog" {
		t.Errorf("notify without notify-send: %q", got)
	}
}
