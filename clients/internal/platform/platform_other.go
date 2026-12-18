//go:build !windows && !(darwin && cgo)

package platform

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	"github.com/andras-tim/seqnum-dispenser/clients/internal/icon"
)

// Linux (and other X11 / Wayland) desktops, through libraries, not command line tools:
//   - notifications: the freedesktop Notifications D-Bus service, with the app's name and its icon;
//   - clipboard: Klipper's D-Bus API where it runs (KDE, X11 or Wayland), otherwise the X11 CLIPBOARD selection,
//     owned by this long-running process; Wayland desktops bridge it through Xwayland. A Wayland session with
//     neither (no Klipper, no Xwayland) has no clipboard here.

var appName = "Sequence numbers" // replaced by Init with the name in the UI language

func initPlatform(name string) error {
	appName = name
	return nil
}

func notify(title, body string) error {
	conn, err := dbus.SessionBus()
	if err != nil {
		return fmt.Errorf("session bus: %w", err)
	}
	img := icon.Image(64, icon.Color)
	// image-data is (iiibiiay): width, height, rowstride, has alpha, bits per sample, channels, RGBA bytes
	imageData := struct {
		W, H, Stride int32
		Alpha        bool
		Bits, Chans  int32
		Data         []byte
	}{int32(img.Rect.Dx()), int32(img.Rect.Dy()), int32(img.Stride), true, 8, 4, img.Pix}
	hints := map[string]dbus.Variant{"image-data": dbus.MakeVariant(imageData)}
	obj := conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications")
	return obj.Call("org.freedesktop.Notifications.Notify", 0,
		appName, uint32(0), "", title, body, []string{}, hints, int32(-1)).Err
}

func copyText(text string) error {
	var errs []error
	if conn, err := dbus.SessionBus(); err == nil {
		err = conn.Object("org.kde.klipper", "/klipper").
			Call("org.kde.klipper.klipper.setClipboardContents", 0, text).Err
		if err == nil {
			return nil
		}
		errs = append(errs, fmt.Errorf("klipper: %w", err))
	}
	if err := x11Clipboard.set(text); err != nil {
		return errors.Join(append(errs, fmt.Errorf("X11: %w", err))...)
	}
	return nil
}

// x11Owner serves the CLIPBOARD selection from an unmapped window while this process runs.
type x11Owner struct {
	mu   sync.Mutex
	conn *xgb.Conn
	win  xproto.Window
	text string
	atom map[string]xproto.Atom
}

var x11Clipboard x11Owner

func (o *x11Owner) set(text string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.conn == nil {
		if err := o.open(); err != nil {
			return err
		}
	}
	o.text = text
	xproto.SetSelectionOwner(o.conn, o.win, o.atom["CLIPBOARD"], xproto.TimeCurrentTime)
	reply, err := xproto.GetSelectionOwner(o.conn, o.atom["CLIPBOARD"]).Reply()
	if err != nil {
		return err
	}
	if reply.Owner != o.win {
		return errors.New("another client kept the clipboard")
	}
	return nil
}

func (o *x11Owner) open() error {
	if os.Getenv("DISPLAY") == "" {
		return errors.New("no DISPLAY (no X11 or Xwayland)")
	}
	conn, err := xgb.NewConn()
	if err != nil {
		return err
	}
	o.atom = map[string]xproto.Atom{}
	for _, name := range []string{"CLIPBOARD", "TARGETS", "UTF8_STRING", "TEXT", "STRING"} {
		r, err := xproto.InternAtom(conn, false, uint16(len(name)), name).Reply()
		if err != nil {
			conn.Close()
			return err
		}
		o.atom[name] = r.Atom
	}
	win, err := xproto.NewWindowId(conn)
	if err != nil {
		conn.Close()
		return err
	}
	root := xproto.Setup(conn).DefaultScreen(conn).Root
	if err := xproto.CreateWindowChecked(conn, 0, win, root, 0, 0, 1, 1, 0,
		xproto.WindowClassInputOnly, 0, 0, nil).Check(); err != nil {
		conn.Close()
		return err
	}
	o.conn, o.win = conn, win
	go o.serve(conn)
	return nil
}

// serve answers the paste requests: the list of formats, or the text as UTF-8.
func (o *x11Owner) serve(conn *xgb.Conn) {
	for {
		ev, err := conn.WaitForEvent()
		if ev == nil && err == nil {
			o.mu.Lock()
			o.conn = nil // the next copy opens a new connection
			o.mu.Unlock()
			return
		}
		req, ok := ev.(xproto.SelectionRequestEvent)
		if !ok {
			continue
		}
		o.mu.Lock()
		text, atom := o.text, o.atom
		o.mu.Unlock()
		prop := req.Property
		if prop == xproto.AtomNone {
			prop = req.Target // an obsolete client
		}
		switch req.Target {
		case atom["TARGETS"]:
			targets := []xproto.Atom{atom["TARGETS"], atom["UTF8_STRING"], atom["TEXT"], atom["STRING"]}
			data := make([]byte, 4*len(targets))
			for i, a := range targets {
				xgb.Put32(data[4*i:], uint32(a))
			}
			xproto.ChangeProperty(conn, xproto.PropModeReplace, req.Requestor, prop, xproto.AtomAtom, 32,
				uint32(len(targets)), data)
		case atom["UTF8_STRING"], atom["TEXT"], atom["STRING"]:
			xproto.ChangeProperty(conn, xproto.PropModeReplace, req.Requestor, prop, req.Target, 8,
				uint32(len(text)), []byte(text))
		default:
			prop = xproto.AtomNone // a format we do not have
		}
		reply := xproto.SelectionNotifyEvent{
			Time: req.Time, Requestor: req.Requestor, Selection: req.Selection, Target: req.Target, Property: prop,
		}
		xproto.SendEvent(conn, false, req.Requestor, 0, string(reply.Bytes()))
	}
}

func openURL(url string) error {
	conn, err := dbus.SessionBus()
	if err != nil {
		return fmt.Errorf("session bus: %w", err)
	}
	// the desktop portal (KDE, GNOME, and the sandboxes) opens it in the default browser
	portal := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")
	return portal.Call("org.freedesktop.portal.OpenURI.OpenURI", 0, "", url, map[string]dbus.Variant{}).Err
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

// The freedesktop notification servers have no per-app permission to ask about.
func notificationsBlocked() bool { return false }

func openNotificationSettings() error { return errors.New("no notification settings to open") }

func confirm(string, string, string, string) bool { return false }

func osVersion() string {
	return runtime.GOOS
}

const (
	portalSettings = "org.freedesktop.portal.Settings"
	appearance     = "org.freedesktop.appearance"
)

// darkPanel asks the desktop portal for the color scheme: 1 prefers dark, 2 light, 0 no preference.
func darkPanel() bool {
	conn, err := dbus.SessionBus()
	if err != nil {
		return true
	}
	var v dbus.Variant
	if conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop").
		Call(portalSettings+".ReadOne", 0, appearance, "color-scheme").Store(&v) != nil {
		return true
	}
	scheme, _ := v.Value().(uint32)
	return scheme != 2
}

func onThemeChange(f func()) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return
	}
	if conn.AddMatchSignal(dbus.WithMatchInterface(portalSettings), dbus.WithMatchMember("SettingChanged")) != nil {
		return
	}
	signals := make(chan *dbus.Signal, 8)
	conn.Signal(signals)
	go func() {
		for s := range signals {
			if s.Name != portalSettings+".SettingChanged" || len(s.Body) < 2 {
				continue
			}
			if ns, _ := s.Body[0].(string); ns != appearance {
				continue
			}
			if key, _ := s.Body[1].(string); key == "color-scheme" {
				f()
			}
		}
	}()
}
