package main

import (
	"expense-app/data"
	"expense-app/models"
	"expense-app/pdf"
	"expense-app/ui"
	"fmt"
	"os"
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
var currentRecordType string
var currentSubject string
var currentAccount models.Account
var accounts []models.Account

func showParentDashboard(w fyne.Window, account models.Account,
	onLogout func(),
) {
	users, _ := data.LoadUsers()
	myChildren := []models.User{}
	for _, u := range users {
		if u.ParentUsername == account.Username {
			myChildren = append(myChildren, u)
		}
	}
	w.SetContent(
		ui.ParentDashboard(
			myChildren,
			func(student models.User) {
				w.SetContent(
					ui.ParenStudentPage(
						student,
						func() {
							showParentDashboard(w, account, onLogout)
						},
					),
				)
			},
			func() {
				onLogout()
			},
		),
	)
}

func main() {
	a := app.New()

	accounts, _ = data.LoadAccounts()
	if len(accounts) == 0 {
		accounts = append(accounts, models.Account{
			Username: "admins",
			Password: "1234",
			Role:     models.RoleAdmin,
		})
		data.SaveAccounts(accounts)
	}
	themeSettings, err := data.LoadTheme()
	if err == nil && themeSettings.DarkMode {
		a.Settings().SetTheme(theme.DarkTheme())
	}
	w := a.NewWindow("Quran Memorisation Tracker")
	w.Resize(fyne.NewSize(400, 500))

	rI, err := fyne.LoadResourceFromPath("assets/logo.png")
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

	if len(users) == 0 {
		w.SetContent(
			ui.IntroPage1(w, func() {
				parentNames := []string{}
				for _, acc := range accounts {
					if acc.Role == models.RoleParent {
						parentNames = append(parentNames, acc.Username)
					}
				}
				w.SetContent(
					ui.CreateUserPage(parentNames, func(name string, parent string) {
						users = append(users, models.User{
							Name:           name,
							Teacher:        currentAccount.Username,
							ParentUsername: parent,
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

	var showLoginPage func()

	showLoginPage = func() {

		w.SetContent(
			ui.LoginPage(
				accounts,
				func(account models.Account) {
					currentAccount = account

					if account.Role == models.RoleAdmin {

						var showAdminDashboard func()

						showAdminDashboard = func() {
							updatedAccounts, _ := data.LoadAccounts()

							w.SetContent(
								ui.AdminDashboard(
									w,
									updatedAccounts,
									func() {

										w.SetContent(
											ui.CreateTeacherPage(
												func() {
													showAdminDashboard()
												},
											),
										)
									},
									func() {
										w.SetContent(
											ui.CreateParentPage(
												func() {

													showAdminDashboard()

												},
											),
										)
									},

									func() {

										var updatedAccounts []models.Account
										for _, account := range accounts {
											if account.Role == models.RoleAdmin {
												updatedAccounts = append(updatedAccounts, account)
											}
										}
										data.SaveAccounts(updatedAccounts)
										showAdminDashboard()

									},
									func(account models.Account) {
										currentAccount = account

										var showTeacherStudents func()
										showTeacherStudents = func() {
											students, _ := data.LoadUsers()
											myStudents := []models.User{}
											for _, u := range students {
												if u.Teacher == currentAccount.Username {
													myStudents = append(myStudents, u)
												}
											}
											w.SetContent(
												ui.TeacherStudentsPage(
													currentAccount,
													myStudents,
													func(student models.User) {

													},
													func() {

													},
													func() {

													},
												),
											)
										}
										w.SetContent(
											ui.TeacherDashboard(
												account,
												true,
												func() {

													showAdminDashboard()

												},
												func() {
													showTeacherStudents()
													w.SetContent(buildUserSelctUI(a, w))

												},
												func() {
													updatedAccounts := []models.Account{}
													for _, a := range accounts {
														if a.Username != account.Username {
															updatedAccounts = append(updatedAccounts, a)
														}
													}
													data.SaveAccounts(updatedAccounts)
													accounts = updatedAccounts

													updatedUsers := []models.User{}
													showAdminDashboard()
													for _, u := range users {
														if u.Teacher != account.Username {
															updatedUsers = append(updatedUsers, u)
														}
													}

													data.SaveUser(updatedUsers)
													users = updatedUsers
													showAdminDashboard()

												},
											),
										)
									},

									func(account models.Account) {
									},
									func() {
										//edit class
										teacherAccounts := []models.Account{}

										for _, a := range accounts {
											if a.Role == models.RoleTeacher {
												teacherAccounts = append(teacherAccounts, a)
											}
										}
										w.SetContent(
											ui.SelectTeacherPage(
												teacherAccounts,
												func(savedAccount models.Account) {
													w.SetContent(
														ui.EditTeacherPage(
															savedAccount,
															func(updatedAccount models.Account) {
																for i, a := range accounts {
																	if a.Username == savedAccount.Username {
																		accounts[i] = updatedAccount
																		break
																	}
																}
																data.SaveAccounts(accounts)
																showAdminDashboard()
															},
															func() {
																showAdminDashboard()
															},
														),
													)
												},
												func() {
													showAdminDashboard()
												},
											),
										)
									},
									func() {
										//edit parent
										parentAccounts := []models.Account{}

										for _, a := range accounts {
											if a.Role == models.RoleParent {
												parentAccounts = append(parentAccounts, a)
											}
										}
										w.SetContent(
											ui.SelectParentPage(
												parentAccounts,
												func(savedAccount models.Account) {
													w.SetContent(
														ui.EditParentPage(
															savedAccount,
															func(updatedAccount models.Account) {
																for i, a := range accounts {
																	if a.Username == savedAccount.Username {
																		accounts[i] = updatedAccount
																		break
																	}
																}
																data.SaveAccounts(accounts)
																showAdminDashboard()
															},
															func() {
																showAdminDashboard()
															},
														),
													)
												},
												func() {
													showAdminDashboard()
												},
											),
										)
									},

									func(account models.Account) {
										//Delete parent
										showAdminDashboard()
									},
									func(account models.Account) {
										//Delete Class
										showAdminDashboard()
									},
									func() {
										//for logout
										showLoginPage()
									},
								),
							)
						}
						showAdminDashboard()
					} else if account.Role == models.RoleParent {
						showParentDashboard(
							w,
							account,
							showLoginPage,
						)

					} else {
						w.SetContent(
							ui.TeacherDashboard(
								account,
								false,
								func() {
									showLoginPage()
								},
								func() {
									w.SetContent(buildUserSelctUI(a, w))
								},
								func() {

								},
							),
						)
					}
				},
			),
		)
	}
	showLoginPage()

	w.ShowAndRun()
}

func buildMainUI(a fyne.App, w fyne.Window) fyne.CanvasObject {
	records := &users[currentUser].Expenses
	if currentRecordType == "Revision" {
		records = &users[currentUser].RevisionRecords
	}
	homeTab := container.NewTabItem(
		"Home",

		ui.HomePage(
			w,
			users[currentUser].Name,
			currentRecordType,
			records,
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
			func() {
				w.SetContent(buildUserSelctUI(a, w))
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
			myStudents := []models.User{}
			for _, u := range users {
				if u.Teacher == currentAccount.Username {
					myStudents = append(myStudents, u)
				}
			}

			err := pdf.ExportUsersExpensePDF(myStudents)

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
	students := []models.User{}
	studentIndices := []int{}
	for i, u := range users {
		if u.Teacher == currentAccount.Username {
			students = append(students, u)
			studentIndices = append(studentIndices, i)
		}
	}
	fmt.Println("All users:", len(users))
	fmt.Println("My students:", len(students))
	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("Search")
	filteredIndices := make([]int, len(students))
	for i := range students {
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
					students[userIndex].Name,
			)
		},
	)
	searchEntry.OnChanged = func(text string) {
		filteredIndices = nil
		for i, user := range students {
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
		currentUser = studentIndices[filteredIndices[id]]
		w.SetContent(
			ui.SelectClassPage(
				users[currentUser],
				func() {
					w.SetContent(
						ui.SelectRecordTypePage(
							func(recordType string) {
								currentRecordType = recordType
								if recordType == "New Memorisation" {
									w.SetContent(buildMainUI(a, w))
								}
								if recordType == "Revision" {
									w.SetContent(buildMainUI(a, w))
								}
							},

							func() {
								w.SetContent(
									ui.SelectClassPage(
										users[currentUser],
										func() {
											w.SetContent(buildMainUI(a, w))
										},
										func() {
											w.SetContent(buildUserSelctUI(a, w))
										},
										func() {
											w.SetContent(buildUserSelctUI(a, w))
										},
										func() {
											w.SetContent(buildUserSelctUI(a, w))
										},
									),
								)
							},
						),
					)
				},
				func() {
					//academic class
					w.SetContent(
						ui.SelectSubjectPage(
							&users[currentUser],
							func() {
								w.SetContent(buildUserSelctUI(a, w))
							},
							func(subject string) {
								w.SetContent(
									ui.AcademicHomePage(
										w,
										users[currentUser].Name,
										subject,
										&users[currentUser].AcademicRecords,
										func() {
											data.SaveUser(users)

										},
										func() {
											/*users = append(users[:currentUser],
												users[currentUser+1:]...,
											)*/
											data.SaveUsers(users)
											w.SetContent(buildUserSelctUI(a, w))
										},
										func() {
											w.SetContent(buildUserSelctUI(a, w))

										},
									),
								)

							},
						),
					)
				},
				func() {
					w.SetContent(buildUserSelctUI(a, w))
				},
				func() {
					w.SetContent(buildUserSelctUI(a, w))
				},
			),
		)

	}
	addBtn := widget.NewButton("Add New Student",
		func() {
			parentNames := []string{}
			for _, acc := range accounts {
				if acc.Role == models.RoleParent {
					parentNames = append(parentNames, acc.Username)
				}
			}
			w.SetContent(ui.CreateUserPage(parentNames, func(name string, parent string) {
				users = append(users, models.User{
					Name:           name,
					Teacher:        currentAccount.Username,
					ParentUsername: parent,
				})
				data.SaveUsers(users)
				w.SetContent(buildUserSelctUI(a, w))
			}, func() {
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
					remainingUsers := make([]models.User, 0, len(users))
					for _, u := range users {
						if u.Teacher != currentAccount.Username {
							remainingUsers = append(remainingUsers, u)
						}
					}
					users = remainingUsers
					currentUser = -1
					data.SaveUsers(users)
					parentNames := []string{}
					for _, acc := range accounts {
						if acc.Role == models.RoleParent {
							parentNames = append(parentNames, acc.Username)
						}
					}
					w.SetContent(
						ui.CreateUserPage(parentNames, func(name string, parent string) {
							users = append(users, models.User{
								Name:           name,
								Teacher:        currentAccount.Username,
								ParentUsername: parent,
							})
							currentUser = 0
							data.SaveUsers(users)
							w.SetContent(buildUserSelctUI(a, w))
						}, func() {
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

/*
	w.SetContent(
					ui.SelectSubjectPage(
						func(subject string) {
							w.SetContent(
								ui.AcademicHomePage(
									w,
									users[currentUser].Name,
									&users[currentUser].AcademicRecords,
									func() {
										w.SetContent(buildUserSelctUI(a, w))
									},
									func() {
										users = append(users[:currentUser],
										users[currentUser+1:]...,
									)
									data.SaveUsers(users)
									w.SetContent(buildUserSelctUI(a, w))
									},
								),
							)

						},
					)
				)
*/
