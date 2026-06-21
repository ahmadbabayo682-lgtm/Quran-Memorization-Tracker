package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func IntroPage1(w fyne.Window, onStart func()) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.NRGBA{0, 105, 91, 255})
	title := canvas.NewText(
		"Welcome to Quran",
		color.RGBA{255, 255, 255, 255},
	)
	title.Alignment = fyne.TextAlignCenter
	title.TextSize = 28
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	sub1 := canvas.NewText(
		"Memorisation Tracker",
		color.RGBA{255, 255, 255, 255},
	)
	sub1.Alignment = fyne.TextAlignCenter
	sub1.TextSize = 28
	sub1.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	sub2 := canvas.NewText(
		"Track Students Memorisation",
		color.RGBA{255, 152, 0, 255},
	)
	sub2.Alignment = fyne.TextAlignCenter
	sub2.TextSize = 20
	sub2.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	sub3 := canvas.NewText(
		"Progress easily",
		color.RGBA{255, 152, 0, 255},
	)
	sub3.Alignment = fyne.TextAlignCenter
	sub3.TextSize = 20
	sub3.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	content := container.NewCenter(
		container.NewVBox(
			widget.NewLabel(""),
			widget.NewLabel(""),
			widget.NewLabel(""),
			widget.NewLabel(""),
			title,
			sub1,
			sub2,
			sub3,
		),
	)
	dots := container.NewHBox(
		widget.NewLabel("●"),
		widget.NewLabel("○"),
		widget.NewLabel("○"),
		widget.NewLabel("○"),
	)
	button := container.NewVBox(
		container.NewCenter(dots),
		widget.NewLabel(""),
		container.NewCenter(

			widget.NewButton(

				"Next",
				func() {
					w.SetContent(IntroPage2(w, onStart))
				},
			),
		),
		widget.NewLabel(""),
		widget.NewLabel(""),
	)
	page := container.NewBorder(
		nil,
		button,
		nil,
		nil,
		content,
	)
	return container.NewMax(
		bg,
		page,
	)
}
func IntroPage2(w fyne.Window, onStart func()) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.NRGBA{0, 105, 91, 255})

	title := canvas.NewText(
		"Manage Students",
		color.RGBA{255, 255, 255, 255},
	)
	title.TextSize = 22
	title.Alignment = fyne.TextAlignCenter
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	sub1 := canvas.NewText(
		"Add students and monitor their records",
		color.RGBA{255, 152, 0, 255},
	)
	sub1.TextSize = 18
	sub1.Alignment = fyne.TextAlignCenter
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	content := container.NewCenter(

		container.NewVBox(
			widget.NewLabel(""),
			widget.NewLabel(""),
			widget.NewLabel(""),
			widget.NewLabel(""),
			title,
			sub1,
		),
	)
	dots := container.NewHBox(
		widget.NewLabel("○"),
		widget.NewLabel("●"),
		widget.NewLabel("○"),
		widget.NewLabel("○"),
	)
	button := container.NewVBox(
		container.NewCenter(dots),
		widget.NewLabel(""),

		container.NewCenter(
			container.NewHBox(

				widget.NewButton(
					"Back",
					func() {
						w.SetContent(IntroPage1(w, onStart))
					},
				),

				widget.NewButton(
					"Next",
					func() {
						w.SetContent(IntroPage3(w, onStart))
					},
				),
			),
		),
		widget.NewLabel(""),
		widget.NewLabel(""),
	)

	page := container.NewBorder(
		nil,
		button,
		nil,
		nil,
		content,
	)
	return container.NewMax(
		bg,
		page,
	)
}
func IntroPage3(w fyne.Window, onStart func()) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.NRGBA{0, 105, 91, 255})

	title := canvas.NewText(
		"Progress Tracking",
		color.RGBA{255, 255, 255, 255},
	)
	title.TextSize = 22
	title.Alignment = fyne.TextAlignCenter
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	sub1 := canvas.NewText(
		"Track students progress:",
		color.RGBA{255, 152, 0, 255},
	)
	sub1.TextSize = 18
	sub1.Alignment = fyne.TextAlignCenter
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	sub2 := canvas.NewText(
		"Pages, Hizb, Juz, and Khatma",
		color.RGBA{255, 152, 0, 255},
	)
	sub2.TextSize = 18
	sub2.Alignment = fyne.TextAlignCenter
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	content := container.NewCenter(
		container.NewVBox(
			widget.NewLabel(""),
			widget.NewLabel(""),
			widget.NewLabel(""),
			widget.NewLabel(""),
			title,
			sub1,
			sub2,
		),
	)
	dots := container.NewHBox(
		widget.NewLabel("○"),
		widget.NewLabel("○"),
		widget.NewLabel("●"),
		widget.NewLabel("○"),
	)
	button := container.NewVBox(
		container.NewCenter(dots),
		widget.NewLabel(""),

		container.NewCenter(
			container.NewHBox(
				widget.NewButton(
					"Back",
					func() {
						w.SetContent(IntroPage2(w, onStart))
					},
				),
				widget.NewButton(
					"Next",
					func() {
						w.SetContent(IntroPage4(w, onStart))
					},
				),
			),
		),
		widget.NewLabel(""),
		widget.NewLabel(""),
	)
	page := container.NewBorder(
		nil,
		button,
		nil,
		nil,
		content,
	)
	return container.NewMax(
		bg,
		page,
	)
}
func IntroPage4(w fyne.Window, onStart func()) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.NRGBA{0, 105, 91, 255})

	title := canvas.NewText(
		"Export Report",
		color.RGBA{255, 255, 255, 255},
	)
	title.TextSize = 22
	title.Alignment = fyne.TextAlignCenter
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	sub1 := canvas.NewText(
		"Generate professional PDF reports",
		color.RGBA{255, 152, 0, 255},
	)
	sub1.TextSize = 18
	sub1.Alignment = fyne.TextAlignCenter
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	sub2 := canvas.NewText(
		"for both individual and all students",
		color.RGBA{255, 152, 0, 255},
	)
	sub2.TextSize = 18
	sub2.Alignment = fyne.TextAlignCenter
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}
	content := container.NewCenter(

		container.NewVBox(
			widget.NewLabel(""),
			widget.NewLabel(""),
			widget.NewLabel(""),
			widget.NewLabel(""),
			title,
			sub1,
			sub2,
		),
	)
	dots := container.NewHBox(
		widget.NewLabel("○"),
		widget.NewLabel("○"),
		widget.NewLabel("○"),
		widget.NewLabel("●"),
	)
	button := container.NewVBox(
		container.NewCenter(dots),
		widget.NewLabel(""),

		container.NewCenter(
			container.NewHBox(

				widget.NewButton(
					"Back",
					func() {
						w.SetContent(IntroPage3(w, onStart))
					},
				),

				widget.NewButton(
					"Get Started",
					func() {
						onStart()
					},
				),
			),
		),
		widget.NewLabel(""),
		widget.NewLabel(""),
	)

	page := container.NewBorder(
		nil,
		button,
		nil,
		nil,
		content,
	)
	return container.NewMax(
		bg,
		page,
	)
}
