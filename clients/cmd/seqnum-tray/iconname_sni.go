//go:build !darwin && !windows

package main

import "fyne.io/systray"

// setIconName shows the icon by its name in the theme directory dir, which the StatusNotifierItem host loads.
// The theme path goes first: the name's NewIcon signal makes the host read both.
func setIconName(dir, name string) {
	systray.SetIconThemePath(dir)
	systray.SetIconName(name)
}
