package models

type AcademicRecord struct {
	Subject         string  `jon:"subject"`
	FirstTest       float64 `jon:"first_test"`
	SecondTest      float64 `jon:"second_test"`
	ThirdTest       float64 `jon:"third_test"`
	Exam            float64 `jon:"exam"`
	Total           float64 `jon:"Total"`
	Grade           string  `jon:"grade"`
	Remark          string  `jon:"remark"`
	ClassAverage    float64 `jon:"class_average"`
	SubjectPosition int     `jon:"class_position"`
	Teacher         string  `jon:"teacher"`
	Date            string  `jon:"date"`
}
