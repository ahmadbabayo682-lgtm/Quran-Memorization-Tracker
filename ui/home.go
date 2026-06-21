package ui

import (
	"expense-app/data"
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

func HomePage(w fyne.Window, userName string,
	expenses *[]models.Expense,
	onSwitchUser func(),
	onDeleteUser func(),

	onSave func(),

) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.NRGBA{6, 22, 120, 255})
	studentLabel := widget.NewLabel(
		"Student: " + userName,
	)
	selectedIndex := -1

	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Surah & Aayah, eg: Baqarah, 1 - 10")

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

	deleteBtn := widget.NewButton("Delete Record", func() {
		if selectedIndex == -1 {
			return
		}

		*expenses = append((*expenses)[:selectedIndex],
			(*expenses)[selectedIndex+1:]...)

		selectedIndex = -1

		updateUI()
		onSave()
	})

	addButton := widget.NewButton(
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

	onSwitchUserButton := widget.NewButton(
		"Switch Student",
		func() {
			onSwitchUser()
		},
	)

	deleteUserBtn := widget.NewButton(
		"Delete This Student",
		func() {
			dialog.NewConfirm(
				"Delete This User",
				"Are sure you wantto delete this student?",
				func(ok bool) {
					if ok {
						onDeleteUser()
					}
				},
				w,
			).Show()
		},
	)

	deleteAllExBtn := widget.NewButton(
		"Delete All Record",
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

	backupButton := widget.NewButton(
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

	title := canvas.NewText(
		"Student Records",
		color.RGBA{255, 152, 0, 255},
	)
	title.TextSize = 24
	title.TextStyle.Bold = true

	btn1 := container.NewGridWithColumns(
		3,
		addButton,
		deleteBtn,
		onSwitchUserButton,
	)

	btn2 := container.NewGridWithColumns(
		3,
		deleteAllExBtn,
		deleteUserBtn,
		backupButton,
	)

	totalCard := widget.NewCard(
		"Progress",
		"",
		totalLabel,
	)

	page := container.NewVBox(
		title,
		studentLabel,
		nameEntry,
		priceEntry,
		btn1,
		list,
		totalCard,
		countLabel,
		btn2,
		//restoreButton,
		//exportPdfBtn,
	)
	return container.NewMax(
		bg,
		page,
	)
}
