package pdf

import (
	"expense-app/models"
	"fmt"
	"time"

	"github.com/jung-kurt/gofpdf"
)

func ExportUsersExpensePDF(users []models.User) error {
	fmt.Println("PDF button clicked")
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	//             Header
	pdf.SetFont("Arial", "B", 18)
	pdf.Cell(190, 10, "QURAN STUDENTS REPORT")
	pdf.Ln(12)

	pdf.SetFont("Arial", "", 12)
	pdf.Cell(190, 10, "Generated:"+time.Now().Format("2006-01-02"))
	pdf.Ln(10)
	pdf.Ln(5)
	//             Table Header
	pdf.SetFont("Arial", "B", 12)

	pdf.Cell(10, 10, "No")
	pdf.Cell(40, 10, "Student")
	pdf.Cell(20, 10, "Attend")
	pdf.Cell(20, 10, "pages")
	pdf.Cell(15, 10, "Hizb")
	pdf.Cell(15, 10, "Juz")
	pdf.Cell(25, 10, "Khatma %")
	pdf.Cell(40, 10, "Last Date")
	pdf.Ln(10)
	//               Data
	pdf.SetFont("Arial", "", 12)

	for i, u := range users {

		attendance := len(u.Expenses)

		pages := 0.0

		lastDate := ""

		for _, e := range u.Expenses {
			pages += e.Price
			lastDate = e.Date
		}

		hizb := int(pages / 10)
		juz := int(pages / 20)
		khatma := (pages / 604) * 100

		pdf.Cell(10, 10, fmt.Sprintf("%d", i+1))
		pdf.Cell(40, 10, u.Name)
		pdf.Cell(20, 10, fmt.Sprintf("%d", attendance))
		pdf.Cell(20, 10, fmt.Sprintf("%.1f", pages))
		pdf.Cell(15, 10, fmt.Sprintf("%d", hizb))
		pdf.Cell(15, 10, fmt.Sprintf("%d", juz))
		pdf.Cell(25, 10, fmt.Sprintf("%.1f", khatma))
		pdf.Cell(40, 10, lastDate)
		pdf.Ln(10)
	}
	//                  Save
	err :=
		pdf.OutputFileAndClose("Students_report.pdf")
	if err != nil {
		return err
	}
	fmt.Println("PDF saved successfully")
	return nil
}
func ExportStudentPDF(user models.User) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	//             Header
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(40, 10, "QURAN STUDENT REPORT")
	pdf.Ln(12)
	//      student name
	pdf.SetFont("Arial", "", 14)
	pdf.Cell(40, 10, "Name: "+user.Name)
	pdf.Ln(10)

	attendDayys := len(user.Expenses)

	totalPages := 0.0
	for _, exp := range user.Expenses {
		totalPages += exp.Price
	}
	totalHizb := totalPages / 10
	totalJuz := totalPages / 20
	khatma := (totalPages / 604) * 100

	pdf.Cell(
		190,
		10,
		fmt.Sprintf(
			"Attedance: %d days", attendDayys),
	)
	pdf.Ln(15)

	pdf.Cell(190, 10, fmt.Sprintf("Total Pages: %.0f", totalPages))
	pdf.Ln(8)

	pdf.Cell(190, 10, fmt.Sprintf("Total Hizb: %.1f", totalHizb))
	pdf.Ln(8)

	pdf.Cell(190, 10, fmt.Sprintf("Total Juz: %.1f", totalJuz))
	pdf.Ln(8)

	pdf.Cell(190, 10, fmt.Sprintf("Khtma Progress: %.1f%%", khatma))
	pdf.Ln(8)

	// table header
	pdf.SetFont("Arial", "B", 12)

	pdf.Cell(50, 10, "Surah")
	pdf.Cell(20, 10, "Pages")
	pdf.Cell(80, 10, "Date")
	pdf.Ln(10)

	pdf.Cell(190, 0,
		"------------------------------------------------------------------------------")
	pdf.Ln(10)
	//     data
	pdf.SetFont("Arial", "", 12)

	for _, exp := range user.Expenses {
		fmt.Println("Date =", exp.Date)

		pdf.Cell(50, 10, exp.Name)
		pdf.Cell(
			20,
			10,
			fmt.Sprintf("%.0f", exp.Price),
		)

		pdf.Cell(
			90,
			10,
			exp.Date,
		)
		pdf.Ln(8)
	}

	err := pdf.OutputFileAndClose(user.Name + "_report.pdf")
	if err != nil {
		fmt.Println("PDF ERROR", err)
		return err
	}
	fmt.Println("Sudent PDF saved Successfully")
	return nil
}
