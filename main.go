package main

import (
	"image-viewer/page1"
	"image-viewer/windows/config"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

func main() {

	app := app.New()

	mainWindows := app.NewWindow("Image Views")
	mainWindows.Resize(fyne.NewSize(config.WINDOWWIDTH, config.WINDOWHEIGTH))

	page1 := page1.PageOne(mainWindows)

	// page utama | simpan di stack agar jika ada perubahan cukup ganti tumpukan
	mainPage := container.New(layout.NewStackLayout(), page1)

	page1.Show()

	mainWindows.SetContent(mainPage)
	mainWindows.Show()

	app.Run()

}
