package ui

import (
	"expense-app/models"
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func ParenStudentPage(
	student models.User,
	onLogout func(),
) fyne.CanvasObject {

	headerBag := canvas.NewRectangle(color.RGBA{0, 70, 50, 255})
	headerBag.SetMinSize(fyne.NewSize(20, 70))
	content := container.NewVBox()
	title := canvas.NewText("Student Progress", color.White)
	title.Alignment = fyne.TextAlignCenter
	title.TextSize = 26
	title.TextStyle.Bold = true

	studentLabel := canvas.NewText(
		"Student: "+student.Name,
		color.RGBA{0, 120, 255, 255},
	)
	studentLabel.TextSize = 18
	studentLabel.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	total := 0.0
	for _, record := range student.Expenses {

		total += record.Price
	}
	hizb := int(total / 10)
	juz := int(total / 20)
	completion := (total / 604) * 100

	content.Add(widget.NewSeparator())
	content.Add(widget.NewLabel(
		fmt.Sprintf(
			"Total Pages : %.0f\nTotal Hizb : %d\nTotal Juz: %d\nKhatma Progress: %.1f%%",
			total,
			hizb,
			juz,
			completion,
		),
	))
	content.Add(widget.NewLabel(
		fmt.Sprintf("Class Attendance: %d",
			len(student.Expenses),
		),
	))

	recordsBox := container.NewVBox()

	for i := len(student.Expenses) - 1; i >= 0; i-- {
		record := student.Expenses[i]

		number := len(student.Expenses) - i

		recordsBox.Add(
			container.NewVBox(
				widget.NewLabel(
					fmt.Sprintf("%d. %s", number, record.Name),
				),
				widget.NewLabel(fmt.Sprintf("Page/Pages: %.0f", record.Price)),
				widget.NewLabel(
					fmt.Sprintf("Date: %s", record.Date),
				),
				widget.NewSeparator(),
			),
		)
	}
	recordsScroll := container.NewVScroll(recordsBox)
	recordsScroll.SetMinSize(fyne.NewSize(0, 220))

	content.Add(widget.NewSeparator())

	recordsTitle := canvas.NewText("Recent Records",
		color.RGBA{254, 150, 53, 255})

	recordsTitle.TextSize = 18
	recordsTitle.TextStyle.Bold = true

	content.Add(recordsTitle)

	content.Add(recordsScroll)

	logoutButton := NewLogoutButton(func() {
		onLogout()
	})

	/*	backButton := NewLogoutButton("Back", func() {
			onBack()
		})
		backButton.Importance = widget.HighImportance
		content.Add(backButton)
	*/
	header := container.NewStack(

		headerBag,
		container.NewPadded(title),
	)
	return container.NewVBox(
		header,
		studentLabel,
		content,
		widget.NewLabel(""),
		logoutButton,
	)
}
