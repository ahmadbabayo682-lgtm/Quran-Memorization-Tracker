package ui

import (
	"expense-app/data"
	"expense-app/models"

	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func AdminDashboard(
	w fyne.Window,
	accounts []models.Account,
	onCreateTeacher func(),
	onCreateParent func(),
	onDeleteAllTeachers func(),

	onOpenTeacher func(models.Account),
	onOpenParent func(models.Account),

	onEditTeacher func(),
	onEditParent func(),

	onDeleteParent func(models.Account),
	onDeleteTeacher func(models.Account),
	onLogout func(),

) fyne.CanvasObject {

	headerBag := canvas.NewRectangle(color.RGBA{0, 70, 50, 255})
	headerBag.SetMinSize(fyne.NewSize(0, 100))

	title := canvas.NewText(
		"🛡️ School Dashboard",
		color.White,
	)
	title.Alignment = fyne.TextAlignCenter
	title.TextSize = 28
	title.TextStyle = fyne.TextStyle{Bold: true}

	subtitle := canvas.NewText(
		"Manage Teachers and Parent",
		color.White,
	)
	subtitle.Alignment = fyne.TextAlignCenter
	subtitle.TextSize = 16
	header := container.NewMax(
		headerBag,
		container.NewVBox(
			layout.NewSpacer(),
			container.NewPadded(title),
			container.NewPadded(subtitle),
			layout.NewSpacer(),
		),
	)

	createClass := NewCreateButton("Create Class", func() {
		onCreateTeacher()
	})

	createPa := NewCreateButton("Create Parent", func() {
		onCreateParent()
	})

	editClass := NewDeleteButton("Edit Class", func() {
		onEditTeacher()
	})

	editParent := NewDeleteButton("Edit Parent", func() {
		onEditParent()
	})

	buttons := container.NewGridWithColumns(
		2,
		createClass,
		createPa,
		editClass,
		editParent,
	)
	teacherList := container.NewVBox()
	teacherList.Add(
		NewSectionHeader("🏫 Classes"),
	)

	for _, account := range accounts {
		if account.Role == models.RoleTeacher {

			teacher := account

			deleteBtn := widget.NewButton("🗑️  Delete  ", func() {
				dialog.NewConfirm(
					"Confirm Delete",
					"Are sure you want to delete this class",
					func(ok bool) {
						if !ok {
							return
						}
						var updatedAccounts []models.Account
						for _, a := range accounts {
							if a.Username != account.Username {
								updatedAccounts = append(updatedAccounts, a)
							}
						}
						if err := data.SaveAccounts(updatedAccounts); err != nil {
							dialog.ShowError(err, fyne.CurrentApp().Driver().AllWindows()[0])
							return
						}
						if err := data.SaveAccounts(updatedAccounts); err != nil {
							dialog.ShowError(err, fyne.CurrentApp().Driver().AllWindows()[0])
							return
						}
						onDeleteTeacher(account)

					},
					fyne.CurrentApp().Driver().AllWindows()[0],
				).Show()

			})
			row := container.NewBorder(
				nil,
				nil,
				nil,
				deleteBtn,
				widget.NewButton(teacher.Username,
					func() {
						onOpenTeacher(teacher)

					}),
			)
			teacherList.Add(row)
			deleteBtn.Importance = widget.DangerImportance

		}

	}
	teacherScroll := container.NewVScroll(teacherList)
	teacherScroll.SetMinSize(fyne.NewSize(0, 165))

	parentList := container.NewVBox()
	parentList.Add(
		NewSectionHeader("👥 Parents"),
	)

	for _, account := range accounts {
		if account.Role == models.RoleParent {
			parent := account

			deleteBtn := widget.NewButton("🗑️  Delete  ", func() {
				dialog.NewConfirm(
					"Confirm Delete",
					"Are sure you want to delete this parent",
					func(ok bool) {
						if !ok {
							return
						}
						var updatedAccounts []models.Account
						for _, a := range accounts {
							if a.Username != account.Username {
								updatedAccounts = append(updatedAccounts, a)
							}
						}
						if err := data.SaveAccounts(updatedAccounts); err != nil {
							dialog.ShowError(err, fyne.CurrentApp().Driver().AllWindows()[0])
							return
						}
						onDeleteParent(account)

					},
					fyne.CurrentApp().Driver().AllWindows()[0],
				).Show()
			})
			row := container.NewBorder(
				nil,
				nil,
				nil,
				deleteBtn,
				widget.NewButton(parent.Username,
					func() {
						onOpenParent(parent)

					}),
			)
			parentList.Add(row)
			deleteBtn.Importance = widget.DangerImportance

		}
	}
	parentScroll := container.NewVScroll(parentList)
	parentScroll.SetMinSize(fyne.NewSize(0, 165))

	logoutButton := NewLogoutButton(func() {
		onLogout()
	})
	page := container.NewVBox(
		header,
		container.NewPadded(buttons),
		teacherScroll,
		widget.NewSeparator(),
		parentScroll,
		widget.NewSeparator(),
		logoutButton,
	)
	var sidebar *widget.PopUp

	sidebar = widget.NewPopUp(
		NewSidebar(
			func() {
				sidebar.Hide()
			},
			func() {
				sidebar.Hide()

			},
			func() {
				sidebar.Hide()
			},
			func() {
				sidebar.Hide()
			},
			func() {
				sidebar.Hide()
				dialog.ShowInformation(
					"About",
					"Quran Memorisation Tracker\n\nVersion 1.0",
					w,
				)
			},
			func() {
				sidebar.Hide()
			},
		),
		w.Canvas(),
	)
	sidebar.Hide()
	menuButton := widget.NewButtonWithIcon(
		"",
		theme.MenuIcon(),
		func() {
			if sidebar.Visible() {
				sidebar.Hide()
			} else {
				sidebar.Show()
				sidebar.Move(fyne.NewPos(0, 40))
			}
		},
	)
	topBar := container.NewHBox(
		menuButton,
	)
	return container.NewBorder(

		topBar,
		nil,
		nil,
		nil,
		page,
	)
}
