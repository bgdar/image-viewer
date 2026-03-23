package page1

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

var ppmView *fyne.Container

// box untuk ppm
// tampilkan gambar bambar untuk ppm aja
func PpmViewer() *fyne.Container {
	if ppmView != nil {
		return ppmView
	}
	log.Println("ppm execut")
	ppmView = container.NewVBox(widget.NewLabel("tests"))

	// lakukan di sini ...

	return ppmView
}
