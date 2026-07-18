package ui

import (
	"expense-app/models"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func EditParentPage(
	account models.Account,
	onSave func(models.Account),
	onBack func(),
) fyne.CanvasObject {
	usernameEntry := widget.NewEntry()
	usernameEntry.SetText(account.Username)

	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetText(account.Password)

	return container.NewVBox(
		widget.NewLabel("Edit Parent"),

		widget.NewLabel("Username"),
		usernameEntry,

		widget.NewLabel("Password"),
		passwordEntry,

		widget.NewButton("Save", func() {
			onSave(models.Account{
				Username: usernameEntry.Text,
				Password: passwordEntry.Text,
				Role:     account.Role,
			})
		}),
		widget.NewButton("Back", func() {
			onBack()
		}),
	)
}
