package ui

import (
	"expense-app/models"

	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func ParentDashboard(
	children []models.User,
	onSelectChild func(models.User),
	onLogout func(),
) fyne.CanvasObject {
	//bg := canvas.NewRectangle(color.NRGBA{0, 105, 91, 255})
	headerBag := canvas.NewRectangle(color.RGBA{0, 70, 50, 255})
	headerBag.SetMinSize(fyne.NewSize(0, 100))

	title := canvas.NewText(
		"Parent Dashboard",
		color.White,
	)
	title.Alignment = fyne.TextAlignCenter
	title.TextSize = 28
	title.TextStyle = fyne.TextStyle{Bold: true}

	subtitle := canvas.NewText(
		"Track Child Performance",
		color.White,
	)
	subtitle.Alignment = fyne.TextAlignCenter
	subtitle.TextSize = 16

	header := container.NewMax(
		headerBag,
		container.NewVBox(
			layout.NewSpacer(),
			container.NewPadded(title),
			container.NewPadded(subtitle),
			layout.NewSpacer(),
		),
	)

	content := container.NewVBox()
	content.Add(
		NewSectionHeader("👪 My Children"),
	)

	for _, child := range children {
		c := child
		content.Add(
			widget.NewButton(c.Name, func() {
				onSelectChild(c)
			}),
		)
	}
	childScroll := container.NewVScroll(content)
	childScroll.SetMinSize(fyne.NewSize(0, 190))

	logoutButton := NewLogoutButton(func() {
		onLogout()
	})

	page := container.NewVBox(
		header,
		childScroll,
		widget.NewSeparator(),
		widget.NewLabel(""),
		widget.NewLabel(""),
		widget.NewLabel(""),
		widget.NewLabel(""),
		widget.NewLabel(""),
		widget.NewLabel(""),
		logoutButton,
	)
	return container.NewMax(

		page,
	)
}
