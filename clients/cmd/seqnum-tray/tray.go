package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"fyne.io/systray"

	"github.com/andras-tim/seqnum-dispenser/clients/internal/api"
	"github.com/andras-tim/seqnum-dispenser/clients/internal/i18n"
	"github.com/andras-tim/seqnum-dispenser/clients/internal/icon"
	"github.com/andras-tim/seqnum-dispenser/clients/internal/platform"
	"github.com/andras-tim/seqnum-dispenser/clients/internal/tray"
)

const (
	refreshEvery = 5 * time.Minute
	relabelEvery = time.Second // the relative times move on; the menu changes only when a label does
	// the OS has answered the first-start notification request by then
	notifyOfferAfter = 10 * time.Second
)

// menuView adapts the systray menu to tray.View.
type menuView struct {
	shown  []string
	text   i18n.Messages
	title  *systray.MenuItem
	status *systray.MenuItem
	recent [tray.RecentCount]*systray.MenuItem
}

func (v *menuView) SetRecent(labels []string) {
	if v.shown != nil && strings.Join(v.shown, "\n") == strings.Join(labels, "\n") {
		return
	}
	v.shown = append([]string{}, labels...)
	if len(labels) == 0 {
		v.title.SetTitle(v.text.T(i18n.NoNumbers))
	} else {
		v.title.SetTitle(v.text.T(i18n.MenuTitle))
	}
	for i, item := range v.recent {
		if i < len(labels) {
			item.SetTitle(labels[i])
			item.Show()
		} else {
			item.Hide()
		}
	}
}

func (v *menuView) SetStatus(text string) {
	if text == "" {
		v.status.Hide()
		setIcon(icon.Color)
		return
	}
	v.status.SetTitle(text)
	v.status.Show()
	setIcon(icon.Error)
}

func (v *menuView) SetBusy(busy bool) {
	if busy {
		systray.SetTooltip(v.text.T(i18n.AppName) + ": " + v.text.T(i18n.TooltipBusy))
	} else {
		systray.SetTooltip(v.text.T(i18n.AppName) + ": " + v.text.T(i18n.TooltipIdle))
	}
}

var (
	iconMu    sync.Mutex
	iconStyle = icon.Color
)

// setIcon shows the ticket glyph in the colors of the tray: on macOS a template image, which the menu bar recolors;
// on Windows white or black by the taskbar theme; on Linux a symbolic icon by name, which the tray host recolors to
// its panel, with a white or black pixmap (by the desktop's color scheme) for hosts that load no icon names. An
// error dims the glyph.
func setIcon(style icon.Style) {
	iconMu.Lock()
	defer iconMu.Unlock()
	iconStyle = style
	failed := style == icon.Error
	switch runtime.GOOS {
	case "darwin":
		glyph := icon.Mono(32, false, failed)
		systray.SetTemplateIcon(glyph, glyph)
	case "windows":
		systray.SetIcon(icon.MonoICO(platform.DarkPanel(), failed, 16, 20, 24, 32, 48))
	default:
		systray.SetIcon(icon.Mono(32, platform.DarkPanel(), failed))
		if dir := symbolicDir(); dir != "" {
			name, _ := icon.Symbolic(failed)
			setIconName(dir, name)
		}
	}
}

// refreshIcon redraws the current icon, after the panel switched between light and dark.
func refreshIcon() {
	iconMu.Lock()
	style := iconStyle
	iconMu.Unlock()
	setIcon(style)
}

func runTray(client *api.Client, cfgErr error, text i18n.Messages) {
	systray.Run(func() { onReady(client, cfgErr, text) }, func() {})
}

func onReady(client *api.Client, cfgErr error, text i18n.Messages) {
	setIcon(icon.Color)
	platform.OnThemeChange(refreshIcon)
	systray.SetTitle("")
	view := &menuView{text: text}
	view.title = systray.AddMenuItem(text.T(i18n.MenuTitle), "")
	view.title.Disable()
	view.status = systray.AddMenuItem("", "")
	view.status.Disable()
	view.status.Hide()
	go offerNotifications(text)
	for i := range view.recent {
		view.recent[i] = systray.AddMenuItem("", text.T(i18n.CopyAgainHint))
		view.recent[i].Hide()
	}
	systray.AddSeparator()
	newItem := systray.AddMenuItem(text.T(i18n.NewNumber), text.T(i18n.NewNumberHint))
	openItem := systray.AddMenuItem(text.T(i18n.OpenHistory), text.T(i18n.OpenHint))
	systray.AddSeparator()
	quitItem := systray.AddMenuItem(text.T(i18n.Quit), "")
	view.SetBusy(false)

	ctrl := &tray.Controller{Numbers: client, Platform: platform.Native{}, View: view, Text: text, FormatTime: platform.FormatTime}
	if cfgErr != nil {
		view.SetStatus(cfgErr.Error())
		newItem.Disable()
		openItem.Disable()
	} else {
		systray.SetOnTapped(func() { go issue(ctrl) })
		go refreshLoop(ctrl)
	}

	for i, item := range view.recent {
		i, item := i, item // the Go 1.20 build of the old Macs has a shared loop variable
		go func() {
			for range item.ClickedCh {
				if err := ctrl.CopyRecent(i); err != nil {
					log.Printf("copy: %v", err)
				}
			}
		}()
	}
	go func() {
		for {
			select {
			case <-newItem.ClickedCh:
				go issue(ctrl)
			case <-openItem.ClickedCh:
				if page, err := client.HistoryPage(); err == nil {
					_ = platform.Native{}.OpenURL(page)
				}
			case <-quitItem.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

// offerNotifications asks once per version, while the OS blocks the app's notifications, whether to open their
// settings page; a user who keeps them off is not asked again until the next version.
func offerNotifications(text i18n.Messages) {
	time.Sleep(notifyOfferAfter)
	if !platform.NotificationsBlocked() {
		return
	}
	dir, err := os.UserConfigDir()
	if err != nil || !tray.OfferOnce(filepath.Join(dir, "seqnum-dispenser", "notifications-offered"), version) {
		return
	}
	if platform.Confirm(text.T(i18n.NotifyOff), text.T(i18n.NotifyOffText), text.T(i18n.OpenSettings), text.T(i18n.Later)) {
		if err := platform.OpenNotificationSettings(); err != nil {
			log.Printf("notification settings: %v", err)
		}
	}
}

func issue(ctrl *tray.Controller) {
	if _, err := ctrl.NewNumber(); err != nil {
		log.Printf("new number: %v", err)
	}
}

func refreshLoop(ctrl *tray.Controller) {
	_ = ctrl.Refresh()
	refresh, relabel := time.NewTicker(refreshEvery), time.NewTicker(relabelEvery)
	for {
		select {
		case <-refresh.C:
			_ = ctrl.Refresh()
		case <-relabel.C:
			ctrl.Relabel()
		}
	}
}
