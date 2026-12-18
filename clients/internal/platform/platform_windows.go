//go:build windows

package platform

import (
	"errors"
	"fmt"
	"os/exec"
	"syscall"
	"unsafe"

	toast "git.sr.ht/~jackmordaunt/go-toast/v2"
	"golang.org/x/sys/windows"
)

// Fixed: Windows routes a click on our toasts back to this COM activator id.
const activationGUID = "{6C1F7A4E-2D8B-4F3A-9E51-7B0C2D4A8E13}"

var appName = "Sequence numbers" // replaced by Init with the name in the UI language

func initPlatform(name string) error {
	appName = name
	// Registers the AppUserModelID under HKCU, so the toast shows the app's name; no Start menu shortcut needed.
	return toast.SetAppData(toast.AppData{AppID: name, GUID: activationGUID})
}

func notify(title, body string) error {
	n := toast.Notification{AppID: appName, Title: title, Body: body}
	return n.Push()
}

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	kernel32         = windows.NewLazySystemDLL("kernel32.dll")
	openClipboard    = user32.NewProc("OpenClipboard")
	closeClipboard   = user32.NewProc("CloseClipboard")
	emptyClipboard   = user32.NewProc("EmptyClipboard")
	setClipboardData = user32.NewProc("SetClipboardData")
	globalAlloc      = kernel32.NewProc("GlobalAlloc")
	globalFree       = kernel32.NewProc("GlobalFree")
	globalLock       = kernel32.NewProc("GlobalLock")
	globalUnlock     = kernel32.NewProc("GlobalUnlock")
	rtlMoveMemory    = kernel32.NewProc("RtlMoveMemory")
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
)

func copyText(text string) error {
	utf16, err := syscall.UTF16FromString(text)
	if err != nil {
		return err
	}
	if r, _, err := openClipboard.Call(0); r == 0 {
		return fmt.Errorf("OpenClipboard: %w", err)
	}
	defer closeClipboard.Call()
	if r, _, err := emptyClipboard.Call(); r == 0 {
		return fmt.Errorf("EmptyClipboard: %w", err)
	}
	size := uintptr(len(utf16) * 2)
	h, _, err := globalAlloc.Call(gmemMoveable, size)
	if h == 0 {
		return fmt.Errorf("GlobalAlloc: %w", err)
	}
	p, _, err := globalLock.Call(h)
	if p == 0 {
		globalFree.Call(h)
		return fmt.Errorf("GlobalLock: %w", err)
	}
	// a Go pointer may be passed in a syscall argument; turning p into one would not be safe
	rtlMoveMemory.Call(p, uintptr(unsafe.Pointer(&utf16[0])), size)
	globalUnlock.Call(h)
	if r, _, err := setClipboardData.Call(cfUnicodeText, h); r == 0 {
		globalFree.Call(h)
		return fmt.Errorf("SetClipboardData: %w", err)
	}
	return nil // the clipboard owns the memory now
}

func openURL(url string) error {
	if url == "" {
		return errors.New("no URL")
	}
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

func osVersion() string {
	v := windows.RtlGetVersion()
	return fmt.Sprintf("Windows %d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber)
}

func languages() []string {
	tags, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil {
		return nil
	}
	return tags
}
