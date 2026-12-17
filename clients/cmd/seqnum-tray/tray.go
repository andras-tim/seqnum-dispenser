package main

import (
	"log"
	"runtime"
	"time"

	"fyne.io/systray"

	"github.com/andras-tim/seqnum-dispenser/clients/internal/api"
	"github.com/andras-tim/seqnum-dispenser/clients/internal/icon"
	"github.com/andras-tim/seqnum-dispenser/clients/internal/platform"
	"github.com/andras-tim/seqnum-dispenser/clients/internal/tray"
)

const refreshEvery = 5 * time.Minute

// menuView adapts the systray menu to tray.View.
type menuView struct {
	status *systray.MenuItem
	recent [tray.RecentCount]*systray.MenuItem
}

func (v *menuView) SetRecent(labels []string) {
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
		setIcon(icon.Light)
		return
	}
	v.status.SetTitle(text)
	v.status.Show()
	setIcon(icon.Error)
}

func (v *menuView) SetBusy(busy bool) {
	if busy {
		systray.SetTooltip(appName + ": asking for a number...")
	} else {
		systray.SetTooltip(appName + ": click for a new number")
	}
}

func setIcon(style icon.Style) {
	switch runtime.GOOS {
	case "darwin":
		// a template image follows the light / dark menu bar; an error shows the colored variant
		if style == icon.Error {
			systray.SetIcon(icon.PNG(32, icon.Error))
		} else {
			systray.SetTemplateIcon(icon.PNG(32, icon.Template), icon.PNG(32, icon.Light))
		}
	case "windows":
		systray.SetIcon(icon.ICO(style, 16, 20, 24, 32, 48))
	default:
		systray.SetIcon(icon.PNG(32, style))
	}
}

func runTray(client *api.Client, cfgErr error) {
	systray.Run(func() { onReady(client, cfgErr) }, func() {})
}

func onReady(client *api.Client, cfgErr error) {
	setIcon(icon.Light)
	systray.SetTitle("")
	view := &menuView{}
	view.status = systray.AddMenuItem("", "")
	view.status.Disable()
	view.status.Hide()
	for i := range view.recent {
		view.recent[i] = systray.AddMenuItem("", "Copy this number again")
		view.recent[i].Hide()
	}
	systray.AddSeparator()
	newItem := systray.AddMenuItem("New number", "Get a new number and copy it")
	openItem := systray.AddMenuItem("Open history", "All numbers in the browser")
	systray.AddSeparator()
	quitItem := systray.AddMenuItem("Quit", "")
	view.SetBusy(false)

	ctrl := &tray.Controller{Numbers: client, Platform: platform.Native{}, View: view}
	if cfgErr != nil {
		view.SetStatus(cfgErr.Error())
		newItem.Disable()
		openItem.Disable()
	} else {
		systray.SetOnTapped(func() { go issue(ctrl) })
		go refreshLoop(ctrl)
	}

	for i, item := range view.recent {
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

func issue(ctrl *tray.Controller) {
	if _, err := ctrl.NewNumber(); err != nil {
		log.Printf("new number: %v", err)
	}
}

func refreshLoop(ctrl *tray.Controller) {
	for {
		_ = ctrl.Refresh()
		time.Sleep(refreshEvery)
	}
}
