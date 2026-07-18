package ui

import (
	"expense-app/models"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func SelectTeacherPage(
	teachers []models.Account,
	onSelect func(models.Account),
	onBack func(),
) fyne.CanvasObject {
	title := widget.NewLabel("Select Class")

	teacherList := container.NewVBox()
	for _, teacher := range teachers {
		t := teacher
		teacherList.Add(
			widget.NewButton(t.Username, func() {
				onSelect(t)
			}),
		)
	}
	backButton := widget.NewButton("Back", func() {
		onBack()
	})

	return container.NewBorder(
		title,
		backButton,
		nil,
		nil,
		container.NewScroll(teacherList),
	)
}
