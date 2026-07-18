package ui

import (
	"expense-app/data"
	"expense-app/models"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func SelectSubjectPage(
	user *models.User,
	onBack func(),
	onContinue func(subject string),
) fyne.CanvasObject {
	_ = data.Subjects

	subjectNames := []string{}
	for _, s := range data.Subjects {
		subjectNames = append(subjectNames, s)
	}
	//title := widget.NewLabel("Academic Records")

	subjectSelect := widget.NewSelect(subjectNames, nil)

	subjectSelect.PlaceHolder = "Select Subject"

	continueBtn := widget.NewButton("Next", func() {
		if subjectSelect.Selected == "" {
			return
		}
		onContinue(subjectSelect.Selected)
	})
	backBtn := widget.NewButton("Back", onBack)
	return container.NewVBox(
		//		title,

		subjectSelect,
		continueBtn,
		backBtn,
	)
}
