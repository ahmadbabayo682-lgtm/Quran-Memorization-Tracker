package ui

import (
	"expense-app/models"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func LoginPage(

	accounts []models.Account,
	onLogin func(models.Account),
) fyne.CanvasObject {
	//bg := canvas.NewRectangle(color.NRGBA{0, 70, 50, 255})
	usernameEntry := widget.NewEntry()
	usernameEntry.SetPlaceHolder("Username")

	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetPlaceHolder("Password")

	message := widget.NewLabel("")

	loginBtn := widget.NewButton("Login", func() {
		for _, account := range accounts {
			if account.Username == usernameEntry.Text &&
				account.Password == passwordEntry.Text {
				onLogin(account)
				return
			}
		}
		message.SetText("wrong username or password")
	})
	page := container.NewVBox(
		widget.NewLabel("Login"),
		usernameEntry,
		passwordEntry,
		loginBtn,
		message,
	)
	return container.NewMax(
		//		bg,
		page,
	)
}
