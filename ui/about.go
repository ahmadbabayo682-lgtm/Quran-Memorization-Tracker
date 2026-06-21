package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func AboutPage() fyne.CanvasObject {
	return container.NewVBox(
		widget.NewRichTextFromMarkdown("# Quran Memorisation Tracker"),
		widget.NewSeparator(),
		widget.NewLabel("Version 1.0"),
		widget.NewLabel("Release on: Jun 2026"),
		widget.NewLabel("Developer: فقير إلى رحمة ربه وعفوه وغفرانه"),
		widget.NewLabel("Create with Go Programing Language & Fyne"),
		widget.NewLabel("This Application helps Quran Teachers to"),
		widget.NewLabel("track their students memorisation progress"),
		widget.NewLabel("by adding their names, add their memorisation records"),
		widget.NewLabel("and export proof of records as form of PDF"),
	)
}
