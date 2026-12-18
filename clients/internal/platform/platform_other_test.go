//go:build !windows && !(darwin && cgo)

package platform

import (
	"os"
	"testing"
)

func TestCopyWithoutDisplayOrBusFails(t *testing.T) {
	t.Setenv("DISPLAY", "")
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nonexistent")
	if os.Getenv("CI") == "" && x11Clipboard.conn != nil {
		t.Skip("an X11 connection is already open")
	}
	if err := copyText("2026-0001"); err == nil {
		t.Error("want an error without a clipboard")
	}
}
