package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func SettingsPage(onDark func(), onLight func()) fyne.CanvasObject {
	title := widget.NewLabel("Settings")

	darkMode := widget.NewCheck(
		"Dark Mode",
		func(value bool) {
			if value {
				onDark()
			} else {
				onLight()
			}
		},
	)

	return container.NewVBox(
		//widget.NewLabel("Settings"),
		title,
		darkMode,
	)
}
