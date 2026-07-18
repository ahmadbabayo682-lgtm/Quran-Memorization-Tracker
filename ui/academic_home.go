package ui

import (
	"expense-app/data"
	"expense-app/models"
	"fmt"
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func AcademicHomePage(
	w fyne.Window,
	studentName string,
	subject string,
	records *[]models.AcademicRecord,
	onSave func(),
	onBack func(),
	onDelete func(),
) fyne.CanvasObject {

	users, err := data.LoadUsers()
	if err != nil {
		return nil
	}
	average := calculateClassAverage(users, subject)
	position := calculateSubjectPoition(users, studentName, subject)

	headerBag := canvas.NewRectangle(color.RGBA{0, 70, 50, 255})
	headerBag.SetMinSize(fyne.NewSize(20, 70))

	titleText := "Academic Records"

	title := canvas.NewText(titleText, color.White)
	title.Alignment = fyne.TextAlignCenter
	title.TextSize = 26
	title.TextStyle.Bold = true

	warningLabel := widget.NewLabel("")
	warningLabel.Hide()

	studentLabel := canvas.NewText(
		"Student: "+studentName,
		color.RGBA{0, 120, 255, 255},
	)
	studentLabel.Alignment = fyne.TextAlignCenter
	studentLabel.TextSize = 18
	studentLabel.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	subjectLabel := canvas.NewText(
		"Subject: "+subject,
		color.RGBA{255, 152, 0, 255},
	)
	subjectLabel.Alignment = fyne.TextAlignCenter
	subjectLabel.TextSize = 16
	subjectLabel.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	cALabel := widget.NewLabel(
		fmt.Sprintf("Class Average: %.2f", average),
	)
	sPLabel := widget.NewLabel(
		fmt.Sprintf("Subject Position: %d", position),
	)
	gLabel := widget.NewLabel("Grade: -")
	rLabel := widget.NewLabel("Remark: -")
	for _, rec := range *records {
		if rec.Subject == subject {
			gLabel.SetText(fmt.Sprintf("Grage: %s", rec.Grade))
			rLabel.SetText(fmt.Sprintf("Remark: %s", rec.Remark))
			break
		}
	}

	fTEntry := widget.NewEntry()
	fTEntry.SetPlaceHolder("1st C.A")
	fTEntry.OnChanged = func(string) {
		warningLabel.Hide()
	}

	sTEntry := widget.NewEntry()
	sTEntry.SetPlaceHolder("2nd C.A")
	sTEntry.OnChanged = func(string) {
		warningLabel.Hide()
	}

	tTEntry := widget.NewEntry()
	tTEntry.SetPlaceHolder("3rd C.A (optional)")
	tTEntry.OnChanged = func(string) {
		warningLabel.Hide()
	}

	exEntry := widget.NewEntry()
	exEntry.SetPlaceHolder("Exam")
	exEntry.OnChanged = func(string) {
		warningLabel.Hide()
	}
	var refreshList func()

	subjectRecords := []models.AcademicRecord{}
	reloadSubjectRecords := func() {
		subjectRecords = []models.AcademicRecord{}
		for _, r := range *records {
			if r.Subject == subject {
				subjectRecords = append(subjectRecords, r)
			}
		}
	}

	recordsList := widget.NewList(
		func() int {
			return len(subjectRecords)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			r := subjectRecords[id]
			obj.(*widget.Label).SetText(
				fmt.Sprintf("1st C.A: %.0f 2nd C.A: %0.f 3rd C.A: %0.f Exam: %0.f  Total: %.0f",
					r.FirstTest,
					r.SecondTest,
					r.ThirdTest,
					r.Exam,
					r.Total,
				),
			)
		},
	)
	refreshList = func() {
		recordsList.Refresh()
	}

	saveBtn := widget.NewButton("Save Record", func() {
		firstTest, _ := strconv.ParseFloat(fTEntry.Text, 64)
		secondTest, _ := strconv.ParseFloat(sTEntry.Text, 64)
		thirdTest, _ := strconv.ParseFloat(tTEntry.Text, 64)
		exam, _ := strconv.ParseFloat(exEntry.Text, 64)
		total := firstTest + secondTest + thirdTest + exam
		grade, remark := calculateGradeAndRemark(total)
		record := models.AcademicRecord{
			Subject:         subject,
			FirstTest:       firstTest,
			SecondTest:      secondTest,
			ThirdTest:       thirdTest,
			Exam:            exam,
			Total:           total,
			ClassAverage:    average,
			SubjectPosition: position,
			Grade:           grade,
			Remark:          remark,
		}
		updated := false
		for i := range *records {
			if (*records)[i].Subject == subject {
				if fTEntry.Text != "" {
					if (*records)[i].FirstTest != 0 {
						warningLabel.SetText("❌ 1st C.A has already been recorded")
						warningLabel.Show()
						return
					}
					(*records)[i].FirstTest = firstTest
				}
				if sTEntry.Text != "" {
					if (*records)[i].SecondTest != 0 {
						warningLabel.SetText("❌ 2nd C.A has already been recorded")
						warningLabel.Show()
						return
					}
					(*records)[i].SecondTest = secondTest
				}
				if tTEntry.Text != "" {
					if (*records)[i].ThirdTest != 0 {
						warningLabel.SetText("❌ 3rd C.A has already been recorded")
						warningLabel.Show()
						return
					}
					(*records)[i].ThirdTest = thirdTest
				}
				if exEntry.Text != "" {
					if (*records)[i].Exam != 0 {
						warningLabel.SetText("❌ Exam has already been recorded")
						warningLabel.Show()
						return
					}
					(*records)[i].Exam = exam
				}
				(*records)[i].Total = (*records)[i].FirstTest + (*records)[i].SecondTest + (*records)[i].ThirdTest + (*records)[i].Exam
				(*records)[i].ClassAverage = average
				(*records)[i].SubjectPosition = position
				grade, remark = calculateGradeAndRemark((*records)[i].Total)
				(*records)[i].Grade = grade
				(*records)[i].Remark = remark
				updated = true
				break
			}
		}
		if !updated {
			*records = append(*records, record)
		}
		warningLabel.Hide()
		users, err := data.LoadUsers()
		if err == nil {
			average := calculateClassAverage(users, subject)
			position := calculateSubjectPoition(users, studentName, subject)
			for u := range users {
				for r := range users[u].AcademicRecords {
					if users[u].AcademicRecords[r].Subject == subject {
						users[u].AcademicRecords[r].ClassAverage = average
						users[u].AcademicRecords[r].SubjectPosition = position
					}
				}
			}
			data.SaveUsers(users)
		}
		reloadSubjectRecords()
		refreshList()
		onSave()
		users, _ = data.LoadUsers()
		for _, u := range users {
			if u.Name == studentName {
				*records = u.AcademicRecords
				break
			}
		}
		average = calculateClassAverage(users, subject)
		cALabel.SetText(fmt.Sprintf("Class Average: %.2f", average))
		position = calculateSubjectPoition(users, studentName, subject)
		sPLabel.SetText(fmt.Sprintf("Subject Position: %d", position))
		gLabel.SetText("Grade: -")
		rLabel.SetText("Remark: -")
		for _, rec := range *records {
			if rec.Subject == subject {
				cALabel.SetText(
					fmt.Sprintf("Class Average: %.2f", average),
				)
				sPLabel.SetText(
					fmt.Sprintf("Subject Position: %d", position),
				)
				gLabel.SetText(
					fmt.Sprintf("Grade %s", rec.Grade),
				)
				rLabel.SetText(
					fmt.Sprintf("Remark: %s", rec.Remark),
				)
			}
		}
		fTEntry.SetText("")
		sTEntry.SetText("")
		tTEntry.SetText("")
		exEntry.SetText("")
	})

	deleteBtn := widget.NewButton("Delete Record", func() {
		dialog.NewConfirm(
			"Delete Records",
			fmt.Sprintf("Are you sure want to delete the %s records?", subject),
			func(ok bool) {
				if !ok {
					return
				}
				for i := range *records {
					if (*records)[i].Subject == subject {
						*records = append((*records)[:i], (*records)[i+1:]...)
						reloadSubjectRecords()
						refreshList()
						warningLabel.SetText("✅ Records deleted successfully")
						warningLabel.Show()
						return
					}
				}
				warningLabel.SetText("❌ Records not found")
				warningLabel.Show()
			},
			w,
		).Show()
	})
	editBtn := widget.NewButton("Edit Records", func() {

		for i, rec := range *records {
			if rec.Subject == subject {

				fTEntry.SetText(fmt.Sprintf("%.0f", rec.FirstTest))
				sTEntry.SetText(fmt.Sprintf("%.0f", rec.SecondTest))
				if rec.ThirdTest != 0 {
					tTEntry.SetText(fmt.Sprintf("%.0f", rec.ThirdTest))
				} else {
					tTEntry.SetText("")
				}
				exEntry.SetText(fmt.Sprintf("%.0f", rec.Exam))

				*records = append((*records)[:i],
					(*records)[i+1:]...,
				)
				reloadSubjectRecords()
				refreshList()

				warningLabel.SetText("Records loaded for editing")
				warningLabel.Show()
				return

			}
		}
		warningLabel.SetText("❌ Records not found")
		warningLabel.Show()
	})

	reloadSubjectRecords()

	backBtn := NewLogoutButton(onBack)

	btn1 := container.NewGridWithColumns(
		2,
		fTEntry,
		tTEntry,
		sTEntry,
		exEntry,
	)
	btn2 := container.NewGridWithColumns(2,
		saveBtn,
		deleteBtn,
		editBtn,
	)
	btn3 := container.NewGridWithColumns(
		2,
		cALabel,
		gLabel,
		sPLabel,
		rLabel,
	)
	page := container.NewVBox(
		studentLabel,
		subjectLabel,
		btn3,
		warningLabel,
		btn1,
	)
	header := container.NewStack(
		headerBag,
		container.NewPadded(title),
	)
	return container.NewVBox(
		header,
		page,
		btn2,
		widget.NewSeparator(),
		widget.NewLabel("Existing Records"),
		recordsList,
		backBtn,
	)
}
func calculateClassAverage(users []models.User, subject string) float64 {
	var total float64
	var count int

	for _, student := range users {
		for _, rec := range student.AcademicRecords {
			if rec.Subject == subject {
				total += rec.Total
				count++
			}
		}
	}
	if count == 0 {
		return 0
	}
	return total / float64(count)
}
func calculateSubjectPoition(users []models.User, studentName, subject string) int {
	var totals []float64
	var studentTotal float64
	for _, student := range users {
		for _, rec := range student.AcademicRecords {
			if rec.Subject == subject {
				totals = append(totals, rec.Total)
				if student.Name == studentName {
					studentTotal = rec.Total
				}
			}
		}
	}
	position := 1
	for _, total := range totals {
		if total > studentTotal {
			position++
		}
	}
	return position
}
func calculateGradeAndRemark(total float64) (string, string) {
	switch {
	case total >= 75:
		return "A1", "Excellent"
	case total >= 70:
		return "B2", "Very Good"
	case total >= 65:
		return "B3", "Good"
	case total >= 60:
		return "C4", "Credit"
	case total >= 55:
		return "C5", "Credit"
	case total >= 50:
		return "C6", "Credit"
	case total >= 45:
		return "D7", "Pass"
	case total >= 40:
		return "E8", "Weak Pass"
	default:
		return "F9", "Fail"
	}
}
