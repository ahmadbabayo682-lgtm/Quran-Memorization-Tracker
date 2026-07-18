package ui

import (
	"fyne.io/fyne/v2"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func CreateUserPage(parentNames []string, onCreate func(string, string), onBack ...func()) fyne.CanvasObject {
	name := widget.NewEntry()
	name.SetPlaceHolder("Enter Student Name")
	parentSelect := widget.NewSelect(parentNames, func(value string) {})
	parentSelect.PlaceHolder = "Select Parent"
	btn := widget.NewButton("Create New Student", func() {
		if name.Text == "" {
			return
		}
		onCreate(name.Text, parentSelect.Selected)
	})
	widgets := []fyne.CanvasObject{
		widget.NewLabel("Creata New Student"),
		name,
		parentSelect,
		btn,
	}
	if len(onBack) > 0 && onBack[0] != nil {
		widgets = append(widgets, widget.NewButton("Back", func() {
			onBack[0]()
		}))
	}
	return container.NewVBox(widgets...)
}
