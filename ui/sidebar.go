package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func NewSidebar(
	onDashboard func(),
	onSettings func(),
	onGuide func(),
	onReport func(),
	onAbout func(),
	onLogout func(),
) fyne.CanvasObject {

	/*	return container.NewVBox(
				widget.NewButton("🏫 Dashboard", func() {}),

				widget.NewSeparator(),

				widget.NewButton("Settings", func() {}),
				widget.NewButton("Guide", func() {}),
				widget.NewButton("Report", func() {}),
				widget.NewButton("About", func() {}),

				widget.NewSeparator(),

				widget.NewButton("Logout", func() {}),
			)
		}
	*/
	dash := widget.NewButton("🏫 Dashboard", func() {
		onDashboard()
	})

	set := widget.NewButton("Settings", func() {
		onSettings()
	})

	gui := widget.NewButton("Guide", func() {
		onGuide()
	})

	rep := widget.NewButton("Report", func() {
		onReport()
	})

	abo := widget.NewButton("About", func() {
		onAbout()
	})

	log := widget.NewButton("Logout", func() {
		onLogout()
	})
	log.Importance = widget.HighImportance

	content := container.NewVBox(
		dash,
		widget.NewSeparator(),
		set,
		gui,
		rep,
		abo,
		widget.NewSeparator(),
		log,
	)
	return content
}
