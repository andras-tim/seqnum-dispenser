//go:build darwin && cgo

package platform

/*
#cgo CFLAGS: -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework UserNotifications
#include <stdlib.h>
#include "platform_darwin.h"
*/
import "C"

import (
	"errors"
	"os/exec"
	"strings"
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

func copyText(text string) error {
	ct := C.CString(text)
	defer C.free(unsafe.Pointer(ct))
	if C.seqnum_copy_text(ct) == 0 {
		return errors.New("the pasteboard refused the text")
	}
	return nil
}

func openURL(url string) error {
	return exec.Command("open", url).Run()
}

func languages() []string {
	c := C.seqnum_languages()
	defer C.free(unsafe.Pointer(c))
	return strings.Split(C.GoString(c), ",")
}

func osVersion() string {
	out, err := exec.Command("sw_vers", "-productVersion").Output()
	if err != nil {
		return "macOS"
	}
	return "macOS " + strings.TrimSpace(string(out))
}
