package engine

import (
	"image"
	// "image/color"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"os"

	"fyne.io/fyne/v2/canvas"
	// "fyne.io/fyne/v2/canvas"
)

// from scraft with golang , not fyne.image

// kembalikan Canvas yang bisa langsung di tampilkan ke Contebnt
// Read By pixel
// support Png ,jpg
// return : canvas nya , lebar & tinggi ali gambar nya
func ImagePngJpg(path string) (*canvas.Raster, int, int) {

	file, err := os.Open(path)
	if err != nil {
		log.Println("Error membuka file image")
		return nil, 0, 0
	}

	fileImage, _, err := image.Decode(file)
	if err != nil {
		log.Println("Eror Decode image : ", err.Error())

		return nil, 0, 0

	}

	// log.Println("format : ", format)
	// // log.Println("color at : ", fileImage.At())
	// log.Println("color mode : ", fileImage.ColorModel())

	bounds := fileImage.Bounds()
	width := bounds.Dx()
	heigth := bounds.Dy()

	println("size : ", width, heigth)

	// baca data dari gambar
	// render per pixelc
	canvasResult := canvas.NewRaster(func(w, h int) image.Image {
		imageRgba := image.NewRGBA(image.Rect(0, 0, w, h)) // simpan  rgb gambar

		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {

				// mapping ukuran asliya || agar scale mengikuti ukuran container || tidak pecah
				srcX := x * width / w
				srcY := y * heigth / h

				r, g, b, a := fileImage.At(srcX, srcY).RGBA()

				// set pel pixel untuk warna gambarnya
				imageRgba.Set(x, y, color.RGBA{
					// converted ke unsignet & bit
					uint8(r >> 8),
					uint8(g >> 8),
					uint8(b >> 8),
					uint8(a >> 8),
				})

			}

		}
		return imageRgba
	})

	return canvasResult, width, heigth
}
