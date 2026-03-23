package components

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

func DirOpen(fileSelectedPath binding.String, parent fyne.Window) *fyne.Container {
	// Box untuk menampilkan status
	content := container.NewVBox(
		widget.NewLabel("Belum ada file"),
	)

	// Tombol untuk membuka dialog file
	btn := widget.NewButton("Pilih File", func() {

		dialogFolder := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				log.Println("Error: ", err.Error())
				return
			}

			if reader == nil {
				log.Println("User cancel")
				return
			}

			// Ambil path file
			pathFile := reader.URI().Path()
			log.Println("Path file: ", pathFile)

			if err := fileSelectedPath.Set(pathFile); err != nil {
				log.Println("Error set binding: ", err.Error())
			}

			// Update label di UI
			content.Objects[0].(*widget.Label).SetText("File dipilih: " + pathFile)

		}, parent) // wajib memberikan parent window

		dialogFolder.SetFilter(storage.NewExtensionFileFilter([]string{".png", ".jpg"}))
		dialogFolder.Show()
	})

	content.Add(btn)  // tambahkan tombol ke container
	content.Refresh() // refresh container agar tampil
	return content
}
