package models

type User struct {
	ID              int
	Name            string
	Teacher         string
	Expenses        []Expense
	RevisionRecords []Expense
	AcademicRecords []AcademicRecord
	ParentUsername  string `json:"parent_username"`
}
