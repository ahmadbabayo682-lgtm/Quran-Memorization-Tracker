package ui

import (
	"image/color"

	"fyne.io/fyne/v2"

	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"fyne.io/fyne/v2/widget"
)

func newColoredButton(
	text string,
	bgColor color.Color,
	textColor color.Color,
	tapped func(),
) fyne.CanvasObject {
	background := canvas.NewRectangle(bgColor)
	label := canvas.NewText(text, textColor)
	label.Alignment = fyne.TextAlignCenter
	label.TextStyle = fyne.TextStyle{Bold: true}

	button := widget.NewButton("", tapped)
	button.Importance = widget.LowImportance

	return container.NewStack(
		background,
		container.NewCenter(label),
		button,
	)
}
func NewLogoutButton(onLogout func()) fyne.CanvasObject {
	return newColoredButton(
		"[>>>  Exit",
		color.RGBA{0, 70, 50, 255},
		color.White,
		onLogout,
	)
}
func NewCreateButton(text string, tapped func()) fyne.CanvasObject {
	return newColoredButton(
		text,
		color.RGBA{30, 100, 220, 255},
		color.White,
		tapped,
	)
}
func NewDeleteButton(text string, tapped func()) fyne.CanvasObject {
	return newColoredButton(
		text,
		color.RGBA{254, 150, 53, 255},
		color.White,
		tapped,
	)
}
func NewBackButton(onBack func()) fyne.CanvasObject {
	return newColoredButton(
		"Back",
		color.RGBA{0, 70, 50, 255},
		color.White,
		onBack,
	)
}
func NewSectionHeader(title string) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.RGBA{0, 70, 50, 255})
	bg.SetMinSize(fyne.NewSize(0, 42))
	text := canvas.NewText(title, color.White)
	text.TextStyle = fyne.TextStyle{Bold: true}
	text.TextSize = 20

	content := container.NewPadded(text)

	return container.NewMax(bg, content)
}
