package ui

import (
	"fyne.io/fyne/v2"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func CreateUserPage(onCreate func(string)) fyne.CanvasObject {
	name := widget.NewEntry()
	name.SetPlaceHolder("Enter Student Name")
	btn := widget.NewButton("Create New Student", func() {
		if name.Text == "" {
			return
		}
		onCreate(name.Text)
	})
	return container.NewVBox(
		widget.NewLabel("Creata New Student"),
		name,
		btn,
	)
}
