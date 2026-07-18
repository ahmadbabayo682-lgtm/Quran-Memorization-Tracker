package ui

import (
	"expense-app/models"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func SelectParentPage(
	parents []models.Account,
	onSelect func(models.Account),
	onBack func(),
) fyne.CanvasObject {
	title := widget.NewLabel("Select Parent")

	parentList := container.NewVBox()
	for _, parent := range parents {
		p := parent
		parentList.Add(
			widget.NewButton(p.Username, func() {
				onSelect(p)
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
		container.NewScroll(parentList),
	)
}
