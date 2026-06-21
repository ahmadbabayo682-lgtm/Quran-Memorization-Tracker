package main

import (
	"expense-app/data"
	"expense-app/models"
	"expense-app/pdf"
	"expense-app/ui"
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

var users []models.User
var currentUser int = -1

func main() {
	a := app.New()
	themeSettings, err := data.LoadTheme()
	if err == nil && themeSettings.DarkMode {
		a.Settings().SetTheme(theme.DarkTheme())
	}
	w := a.NewWindow("Quran Memorisation Tracker")
	w.Resize(fyne.NewSize(450, 550))
	/*rI, err := fyne.LoadResourceFromPath("assets/logo.png")
	if err == nil {
		w.SetIcon(rI)
	}

	iconData, _ := os.ReadFile("assets/logo.png")
	a.SetIcon(fyne.NewStaticResource(
		"logo",
		iconData,
	))

	loaded, err := data.LoadUsers()
	if err == nil {
		users = loaded
	}
	*/
	if len(users) == 0 {
		w.SetContent(
			ui.IntroPage1(w, func() {
				w.SetContent(
					ui.CreateUserPage(func(name string) {
						users = append(users, models.User{
							Name: name,
						})
						currentUser = 0
						data.SaveUser(users)
						w.SetContent(buildUserSelctUI(a, w))
					}),
				)
			}),
		)

	} else {
		currentUser = -1

		w.SetContent(
			buildUserSelctUI(a, w),
		)
	}
	w.ShowAndRun()
}

func buildMainUI(a fyne.App, w fyne.Window) fyne.CanvasObject {
	homeTab := container.NewTabItem(
		"Home",
		ui.HomePage(
			w,
			users[currentUser].Name,
			&users[currentUser].Expenses,
			func() {
				w.SetContent(buildUserSelctUI(a, w))
			},
			func() {
				users = append(
					users[:currentUser],
					users[currentUser+1:]...,
				)
				data.SaveUsers(users)
				currentUser = -1
				if len(users) == 0 {
					w.SetContent(buildUserSelctUI(a, w))
				} else {
					w.SetContent(buildUserSelctUI(a, w))
				}
			},
			func() {
				data.SaveUsers(users)
			},
		),
	)

	reportsContent := container.NewVBox(
		widget.NewLabel("Reprt Section"),

		widget.NewButton("Export Current Student PDF", func() {
			fmt.Println("BUTTON CLICKED")
			err := pdf.ExportStudentPDF(users[currentUser])
			if err != nil {
				dialog.ShowError(
					err,
					w,
				)
				return
			}
			dialog.ShowInformation(
				"Success",
				"PDF exprted successfully",
				w,
			)
		}),

		widget.NewButton("Export All Students PDF", func() {

			err := pdf.ExportUsersExpensePDF(users)

			if err != nil {
				dialog.ShowError(
					err,
					w,
				)
				return
			}
			dialog.ShowInformation(
				"Success",
				"PDF exprted successfully",
				w,
			)
		}),
	)

	settingsTab := container.NewTabItem(
		"Settings",
		ui.SettingsPage(
			func() {
				a.Settings().SetTheme(theme.DarkTheme())
				data.SaveTheme(models.ThemeSettings{
					DarkMode: true,
				})
			},
			func() {
				a.Settings().SetTheme(theme.LightTheme())
				data.SaveTheme(models.ThemeSettings{
					DarkMode: false,
				})
			},
		),
	)

	about := container.NewTabItem(
		"About",
		ui.AboutPage(),
	)
	reportsTab := container.NewTabItem("Report", reportsContent)

	return container.NewAppTabs(
		homeTab,
		settingsTab,
		about,
		reportsTab,
	)

}

func buildUserSelctUI(a fyne.App, w fyne.Window) fyne.CanvasObject {

	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("Search")

	//filteredUsers := users

	filteredIndices := make([]int, len(users))

	for i := range users {
		filteredIndices[i] = i
	}

	list := widget.NewList(
		func() int {
			return len(filteredIndices)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},

		func(i widget.ListItemID, obj fyne.CanvasObject) {

			userIndex := filteredIndices[i]

			obj.(*widget.Label).SetText(

				strconv.Itoa(userIndex+1) + ". " +
					users[userIndex].Name,
			)
		},
	)

	searchEntry.OnChanged = func(text string) {
		filteredIndices = nil

		for i, user := range users {
			if strings.Contains(
				strings.ToLower(user.Name),
				strings.ToLower(text),
			) {
				filteredIndices = append(filteredIndices, i)
			}
		}
		list.Refresh()
	}

	list.OnSelected = func(id widget.ListItemID) {
		currentUser = filteredIndices[id]

		w.SetContent(buildMainUI(a, w))
	}

	addBtn := widget.NewButton("Add New Student",
		func() {
			w.SetContent(ui.CreateUserPage(func(name string) {
				users = append(users, models.User{
					Name: name,
				})
				data.SaveUsers(users)
				w.SetContent(buildUserSelctUI(a, w))
			}))
		})

	deleteAllUserBtn := widget.NewButton(
		"Delete All Students",
		func() {
			dialog.NewConfirm(
				"Delete All Students",
				"Are sure you want to delete all your student?",
				func(ok bool) {
					if !ok {
						return
					}

					users = []models.User{}
					currentUser = -1
					data.SaveUsers(users)

					w.SetContent(
						ui.CreateUserPage(func(name string) {

							users = append(users, models.User{
								Name: name,
							})

							currentUser = 0
							data.SaveUsers(users)
							w.SetContent(buildUserSelctUI(a, w))
						}),
					)
				},
				w,
			).Show()
		},
	)
	return container.NewVBox(
		widget.NewRichTextFromMarkdown("# Select Student"),
		searchEntry,
		list,
		addBtn,
		deleteAllUserBtn,
	)

}
