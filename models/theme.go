package models

type ThemeSettings struct {
	DarkMode bool   `json:"dark_mode"`
	FistRun  bool   `json:"first_run"`
	Language string `json:"language"`
}
