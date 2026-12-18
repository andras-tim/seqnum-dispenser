module github.com/andras-tim/seqnum-dispenser/clients

go 1.27

require (
	fyne.io/systray v1.12.2
	git.sr.ht/~jackmordaunt/go-toast/v2 v2.0.3
	github.com/godbus/dbus/v5 v5.1.0
	github.com/jezek/xgb v1.1.1
	golang.org/x/sys v0.51.0
)

require github.com/go-ole/go-ole v1.3.0 // indirect

replace fyne.io/systray => github.com/andras-tim/systray v1.12.2-dras.1
