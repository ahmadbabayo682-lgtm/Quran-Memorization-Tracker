package ui

import (
	"expense-app/models"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func TeacherDashboard(
	account models.Account,
	openByAdmin bool,
	onExit func(),
	onMyStudents func(),
	onDeleteTeacher func(),
) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.NRGBA{0, 70, 50, 255})

	title := canvas.NewText(
		"Teacher Dashboard",
		color.RGBA{255, 255, 255, 255},
	)
	title.Alignment = fyne.TextAlignCenter
	title.TextSize = 28
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	studentLabel := canvas.NewText(
		"Welcome to "+account.Username,
		color.RGBA{255, 255, 255, 255},
	)
	studentLabel.Alignment = fyne.TextAlignCenter
	studentLabel.TextSize = 18
	studentLabel.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	content := container.NewVBox(
		widget.NewButton(
			"My Student",
			func() {
				onMyStudents()
			}),
	)
	if openByAdmin {
		content.Add(
			widget.NewButton("Delete This Teacher", func() {
				onDeleteTeacher()

			}),
		)
		content.Add(
			widget.NewButton("Back", func() {
				onExit()
			}),
		)
	} else {
		content.Add(
			widget.NewButton("Logout", func() {
				onExit()
			}),
		)
	}

	page := container.NewVBox(
		title,
		studentLabel,
		widget.NewLabel(""),
		content,
	)
	return container.NewMax(
		bg,
		page,
	)
}
