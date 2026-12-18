//go:build windows

package platform

import (
	"bytes"
	"errors"
	"fmt"
	"syscall"
	"time"
	"unsafe"

	toast "git.sr.ht/~jackmordaunt/go-toast/v2"
	"git.sr.ht/~jackmordaunt/go-toast/v2/tmpl"
	"git.sr.ht/~jackmordaunt/go-toast/v2/wintoast"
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
	// Notification.Push falls back to a PowerShell script; the WinRT call alone, without it
	n := toast.Notification{
		AppID: appName, Title: title, Body: body,
		ActivationType: toast.Foreground, Duration: toast.Short, Audio: toast.Default,
	}
	var xml bytes.Buffer
	if err := tmpl.XMLTemplate.Execute(&xml, &n); err != nil {
		return err
	}
	return wintoast.Push(appName, xml.String())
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
	getDateFormatEx  = kernel32.NewProc("GetDateFormatEx")
	getTimeFormatEx  = kernel32.NewProc("GetTimeFormatEx")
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
	file, err := windows.UTF16PtrFromString(url)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), file, nil, nil, windows.SW_SHOWNORMAL)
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

const (
	dateLongDate  = 0x2 // DATE_LONGDATE
	timeNoSeconds = 0x2 // TIME_NOSECONDS
)

// The user's long date and short time (no seconds), as the regional settings format them.
func formatTime(t time.Time) string {
	t = t.Local()
	st := windows.Systemtime{
		Year: uint16(t.Year()), Month: uint16(t.Month()), DayOfWeek: uint16(t.Weekday()), Day: uint16(t.Day()),
		Hour: uint16(t.Hour()), Minute: uint16(t.Minute()), Second: uint16(t.Second()),
	}
	format := func(proc *windows.LazyProc, flags uintptr) string {
		var buf [128]uint16
		// a nil locale name is LOCALE_NAME_USER_DEFAULT
		n, _, _ := proc.Call(0, flags, uintptr(unsafe.Pointer(&st)), 0, uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)), 0)
		if n == 0 {
			return ""
		}
		return windows.UTF16ToString(buf[:n])
	}
	date, clock := format(getDateFormatEx, dateLongDate), format(getTimeFormatEx, timeNoSeconds)
	if date == "" || clock == "" {
		return ""
	}
	return date + " " + clock
}
