package ui

import (
	"fyne.io/fyne/v2"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func SelectRecordTypePage(
	onContinue func(recordType string),
	onBack func(),
) fyne.CanvasObject {
	recordSelect := widget.NewSelect([]string{
		"New Memorisation",
		"Revision",
	},
		nil,
	)

	recordSelect.PlaceHolder = "Select Record Type"

	continueBtn := widget.NewButton("Next", func() {
		if recordSelect.Selected == "" {
			return
		}
		onContinue(recordSelect.Selected)
	})

	return container.NewVBox(
		widget.NewRichTextFromMarkdown("# Record Type"),
		recordSelect,
		continueBtn,
		widget.NewButton("Back", func() {
			onBack()
		}),
	)

}
