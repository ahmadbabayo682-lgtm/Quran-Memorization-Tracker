package ui

import (
	"expense-app/models"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func SelectClassPage(
	student models.User,
	onQuran func(),
	onAcademic func(),
	onBack func(),
	onDelete func(),
) fyne.CanvasObject {
	title := canvas.NewText(
		"Select Class",
		color.RGBA{0, 120, 255, 255},
	)
	title.Alignment = fyne.TextAlignCenter
	title.TextSize = 20
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	name := widget.NewLabelWithStyle("🧑 "+student.Name,
		fyne.TextAlignCenter,
		fyne.TextStyle{Bold: true},
	)

	quranBtn := widget.NewButton("📖 Qur'an Class", func() {
		onQuran()
	})
	academicBtn := widget.NewButton("📗 Academic Class", func() {
		onAcademic()
	})
	backBtn := widget.NewButton("Back", func() {
		onBack()
	})
	return container.NewVBox(
		title,
		name,
		widget.NewSeparator(),
		quranBtn,
		academicBtn,
		widget.NewSeparator(),
		backBtn,
	)

}
