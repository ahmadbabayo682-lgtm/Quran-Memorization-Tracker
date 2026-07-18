package ui

import (
	"expense-app/models"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func TeacherStudentsPage(
	account models.Account,
	students []models.User,
	OnSelectClass func(models.User),
	onCreateStudent func(),
	onBack func(),
) fyne.CanvasObject {
	content := container.NewVBox(
		widget.NewLabel("This Teacher Students"),
	)
	if len(students) == 0 {
		content.Add(
			widget.NewButton(
				"Create New Student",
				func() {
					onCreateStudent()
				},
			),
		)
	} else {
		for _, student := range students {
			s := student
			content.Add(
				widget.NewButton(
					s.Name,
					func() {
						fmt.Println("Student button pressed:", s.Name)
						OnSelectClass(s)
					},
				),
			)
		}
	}
	backButton := NewLogoutButton(func() {
		onBack()
	})
	page := container.NewVBox(
		widget.NewLabel(""),
		backButton,
	)
	return container.NewVBox(
		page,
		content,
	)
}
