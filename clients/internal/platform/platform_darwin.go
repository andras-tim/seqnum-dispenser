//go:build darwin && cgo

package platform

/*
#cgo CFLAGS: -fobjc-arc -Werror=unguarded-availability
#cgo LDFLAGS: -framework Cocoa -framework UserNotifications
#include <stdlib.h>
#include "platform_darwin.h"
*/
import "C"

import (
	"errors"
	"strings"
	"time"
	"unsafe"
)

func initPlatform(string) error {
	C.seqnum_notify_init()
	return nil
}

func notify(title, body string) error {
	ct, cb := C.CString(title), C.CString(body)
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(cb))
	C.seqnum_notify(ct, cb)
	return nil
}

func notificationsBlocked() bool { return C.seqnum_notifications_blocked() != 0 }

func openNotificationSettings() error {
	if C.seqnum_open_notification_settings() == 0 {
		return errors.New("could not open the notification settings")
	}
	return nil
}

func confirm(title, text, yes, no string) bool {
	ct, cx, cy, cn := C.CString(title), C.CString(text), C.CString(yes), C.CString(no)
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(cx))
	defer C.free(unsafe.Pointer(cy))
	defer C.free(unsafe.Pointer(cn))
	return C.seqnum_confirm(ct, cx, cy, cn) != 0
}

func copyText(text string) error {
	ct := C.CString(text)
	defer C.free(unsafe.Pointer(ct))
	if C.seqnum_copy_text(ct) == 0 {
		return errors.New("the pasteboard refused the text")
	}
	return nil
}

func openURL(url string) error {
	cu := C.CString(url)
	defer C.free(unsafe.Pointer(cu))
	if C.seqnum_open_url(cu) == 0 {
		return errors.New("could not open " + url)
	}
	return nil
}

func languages() []string {
	c := C.seqnum_languages()
	defer C.free(unsafe.Pointer(c))
	return strings.Split(C.GoString(c), ",")
}

func formatTime(t time.Time) string {
	c := C.seqnum_format_time(C.double(float64(t.UnixNano()) / 1e9))
	defer C.free(unsafe.Pointer(c))
	return C.GoString(c)
}

func osVersion() string {
	c := C.seqnum_os_version()
	defer C.free(unsafe.Pointer(c))
	return "macOS " + C.GoString(c)
}

func darkPanel() bool { return true }

func onThemeChange(func()) {}
