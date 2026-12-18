// Package platform holds the per-OS parts: notifications, clipboard, opening a URL, the OS version.
package platform

import (
	"fmt"
	"runtime"
	"time"
)

// Platform is what the tray needs from the OS; tests replace it.
type Platform interface {
	Notify(title, body string) error
	CopyText(text string) error
	OpenURL(url string) error
}

// Native is the running OS's implementation.
type Native struct{}

func (Native) Notify(title, body string) error { return notify(title, body) }
func (Native) CopyText(text string) error      { return copyText(text) }
func (Native) OpenURL(url string) error        { return openURL(url) }

// Init prepares the OS integration (notification permission, app registration); call once at start.
func Init(appName string) error { return initPlatform(appName) }

// Languages is the user's preferred UI languages from the OS settings, most preferred first (e.g. "hu-HU").
func Languages() []string { return languages() }

// FormatTime is a time in the OS's long date and short time format, from the user's regional settings; "" where
// the OS has no such API here (the caller then uses its own format).
func FormatTime(t time.Time) string { return formatTime(t) }

// UserAgent is the User-Agent of the tray app: seqnum-tray/<version> (<OS> <version>; <arch>).
func UserAgent(version string) string {
	return fmt.Sprintf("seqnum-tray/%s (%s; %s)", version, osVersion(), runtime.GOARCH)
}
