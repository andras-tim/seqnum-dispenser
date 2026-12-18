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

// DarkPanel reports whether the tray sits on a dark panel, for a tray icon in the matching color: the taskbar theme
// on Windows, the desktop portal's color scheme on Linux (a fallback there: the symbolic icon follows the panel
// itself). True when it cannot tell, and on macOS, whose menu bar recolors template icons itself.
func DarkPanel() bool { return darkPanel() }

// OnThemeChange calls f in its own goroutine after the panel switches between light and dark (Windows, Linux).
func OnThemeChange(f func()) { onThemeChange(f) }

// NotificationsBlocked reports whether the user has turned this app's notifications off in the OS settings, where
// the OS keeps such a switch (macOS 10.14+, Windows); false elsewhere and when it cannot tell.
func NotificationsBlocked() bool { return notificationsBlocked() }

// OpenNotificationSettings opens the OS settings page where this app's notifications are turned back on.
func OpenNotificationSettings() error { return openNotificationSettings() }

// Confirm asks a yes / no question in a modal dialog and reports a yes; false where the OS has no dialog here.
// On Windows the buttons are the system's own Yes and No.
func Confirm(title, text, yes, no string) bool { return confirm(title, text, yes, no) }

// UserAgent is the User-Agent of the tray app: seqnum-tray/<version> (<OS> <version>; <arch>).
func UserAgent(version string) string {
	return fmt.Sprintf("seqnum-tray/%s (%s; %s)", version, osVersion(), runtime.GOARCH)
}
