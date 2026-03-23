package page1

import (
	"image-viewer/components"
	"image-viewer/engine"
	"image-viewer/windows/config"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
)

func PngJpgViewer(currX float32, currY float32, fileSelectedPath binding.String, window fyne.Window) *fyne.Container {

	dialogDir := components.DirOpen(fileSelectedPath, window)

	content := container.NewVBox(dialogDir)

	fileSelectedPath.AddListener(binding.NewDataListener(func() {
		// ambil value terbaru
		val, err := fileSelectedPath.Get()
		if err != nil {
			log.Println("Error get binding:", err)
			return
		}

		if len(val) == 0 {
			log.Println("img not execut")
			return
		}

		img, imgW, imgH := engine.ImagePngJpg(val)
		// buat scroll container
		contentImg := container.NewScroll(img)
		img.SetMinSize(fyne.NewSize(float32(imgW), float32(imgH)))

		// 20 untuk border
		var maxSizeWidth float32 = config.WINDOWWIDTH - currX - 20
		var maxSizeHeigth float32 = config.WINDOWHEIGTH - currY - 20

		contentImg.SetMinSize(fyne.NewSize(maxSizeWidth, maxSizeHeigth))

		if len(content.Objects) > 1 {
			if content.Objects[1] != nil {
				content.Objects[1] = contentImg
				content.Refresh()
			}
		} else {
			content.Add(contentImg)
			content.Refresh()
		}

		// reset binding supaya bisa trigger berikutnya
		go func() {
			fileSelectedPath.Set("")
		}()
	}))
	// lakukan di sini ...

	return content

}
