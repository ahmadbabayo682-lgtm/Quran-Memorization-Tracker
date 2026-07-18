package ui

import (
	//	"expense-app/data"
	"expense-app/models"
	"fmt"
	"image/color"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

var user []models.User
var currentAccount models.Account

func HomePage(w fyne.Window, userName string, recordType string,
	expenses *[]models.Expense,
	onSwitchUser func(),
	onDeleteUser func(),

	onSave func(),
	onBack func(),

) fyne.CanvasObject {
	headerBag := canvas.NewRectangle(color.RGBA{20, 90, 60, 255})
	headerBag.SetMinSize(fyne.NewSize(20, 70))
	content := container.NewVBox()

	titleText := "Tahfeez Records"
	if recordType == "Revision" {
		titleText = "Revision Records"
	}

	title := canvas.NewText(titleText, color.White)
	title.Alignment = fyne.TextAlignCenter
	title.TextSize = 26
	title.TextStyle.Bold = true

	studentLabel := canvas.NewText(
		"Student: "+userName,
		color.RGBA{0, 120, 255, 255},
	)
	studentLabel.TextSize = 18
	studentLabel.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	selectedIndex := -1

	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Surah & Aayah, eg: Baqarah 1-10")

	priceEntry := widget.NewEntry()
	priceEntry.SetPlaceHolder("Pages Memorised, eg; 2 or 1 or 0.5")

	totalLabel := widget.NewLabel("Total: 0")
	totalLabel.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	countLabel := widget.NewLabel("")
	countLabel.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	updateUI := func() {

		total := 0.0

		for _, expense := range *expenses {

			total += expense.Price
		}
		hizb := int(total / 10)
		juz := int(total / 20)
		completion := (total / 604) * 100

		totalLabel.SetText(
			fmt.Sprintf(
				"Pages: %.0f\nHizb: %d\nJuz: %d\nKhatma Progress: %.1f%%",
				total,
				hizb,
				juz,
				completion,
			),
		)
		countLabel.SetText(
			fmt.Sprintf("Class Attendance: %d",
				len(*expenses)),
		)

	}

	list := widget.NewList(
		func() int {
			return len(*expenses)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {

			expense := (*expenses)[id]

			obj.(*widget.Label).SetText(
				strconv.Itoa(id+1) + ". " +
					expense.Name +
					" - " +
					strconv.FormatFloat(
						expense.Price,
						'f',
						2,
						64,
					) +
					"  page/pages | " +
					expense.Date,
			)
		},
	)

	list.OnSelected = func(id widget.ListItemID) {
		selectedIndex = id
	}

	deleteBtn := NewDeleteButton("Delete Records", func() {
		if selectedIndex == -1 {
			return
		}

		*expenses = append((*expenses)[:selectedIndex],
			(*expenses)[selectedIndex+1:]...)

		selectedIndex = -1

		updateUI()
		onSave()
	})

	addButton := NewCreateButton(
		"Add Records",
		func() {
			price, err := strconv.ParseFloat(
				priceEntry.Text,
				64,
			)
			if err != nil {
				return
			}
			*expenses = append(
				*expenses,
				models.Expense{
					Name:  nameEntry.Text,
					Price: price,
					Date:  time.Now().Format("Mon / 02/01/2006  15:04"),
				},
			)
			list.Refresh()
			updateUI()
			onSave()

			nameEntry.SetText("")
			priceEntry.SetText("")
		},
	)

	updateUI()

	/*onSwitchUserButton := widget.NewButton(
		"Switch Student",
		func() {
			onSwitchUser()
		},
	)*/

	deleteUserBtn := NewDeleteButton(
		"Delete This Student",
		func() {
			dialog.NewConfirm(
				"Delete This User",
				"Are sure you wantto delete this student?",
				func(ok bool) {
					if ok {
						onDeleteUser()
					}
					remainingUser := make([]models.User, 0, len(user))
					for _, u := range user {
						if u.Teacher != currentAccount.Username {
							remainingUser = append(remainingUser, u)
						}
					}
					user = remainingUser
				},
				w,
			).Show()
		},
	)

	deleteAllExBtn := NewCreateButton(
		"Delete All Records",
		func() {
			dialog.NewConfirm(
				"Delete All Records",
				"Are you sure want to delete all records for this student?",
				func(ok bool) {
					if ok {
						*expenses = []models.Expense{}
						onSave()
						updateUI()
						list.Refresh()
					}
				},
				w,
			).Show()
		},
	)

	/*	backupButton := widget.NewButton(
			"Backup Data",
			func() {
				err := data.CreateBackup()
				if err != nil {
					dialog.ShowError(err, w)
					return
				}
				dialog.ShowInformation(
					"Bakup",
					"Coming soon",
					w,
				)
			},
		)

		/*restoreButton := widget.NewButton(
			"Restore Backup",
			func() {
				err := data.CreateBackup()
				if err != nil {
					dialog.ShowError(err, w)
					return
				}
				dialog.ShowInformation(
					"Restore",
					"Backup restored successfully",
					w,
				)
			},
		)*/

	btn1 := container.NewGridWithColumns(
		2,
		addButton,
		deleteAllExBtn,
		deleteBtn,
		deleteUserBtn,
		//onSwitchUserButton,
	)

	totalCard := widget.NewCard(
		"Progress",
		"",
		totalLabel,
	)

	page := container.NewVBox(
		studentLabel,
		nameEntry,
		priceEntry,
		btn1,
		list,
		totalCard,
		countLabel,
	)
	backButton := NewLogoutButton(func() {
		onBack()
	})
	header := container.NewStack(
		headerBag,
		container.NewPadded(title),
	)
	return container.NewVBox(
		header,
		page,
		content,
		widget.NewLabel(""),
		backButton,
	)
}
