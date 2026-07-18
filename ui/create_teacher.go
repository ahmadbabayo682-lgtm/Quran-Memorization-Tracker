package ui

import (
	"expense-app/data"
	"expense-app/models"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func CreateTeacherPage(
	onBack func(),
) fyne.CanvasObject {
	usernameEntry := widget.NewEntry()
	usernameEntry.SetPlaceHolder("Username")

	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetPlaceHolder("Password")

	message := widget.NewLabel("")

	saveBtn := widget.NewButton(
		"Save",
		func() {
			accounts, _ := data.LoadAccounts()
			accounts = append(
				accounts,
				models.Account{
					Username: usernameEntry.Text,
					Password: passwordEntry.Text,
					Role:     models.RoleTeacher,
				},
			)
			err := data.SaveAccounts(accounts)
			if err != nil {
				message.SetText("Error saving teacher")
				return
			}
			onBack()
		},
	)
	return container.NewVBox(
		widget.NewLabel(
			"Create Class"),
		usernameEntry,
		passwordEntry,
		saveBtn,
		message,
	)
}
