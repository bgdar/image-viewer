package page1

// Page 1
// page utama untuk handle Image Viewer

import (
	"image/color"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// binding declarasi start
var isContent binding.Int = binding.NewInt() // binding untuk selected content yang di sebelah kiri
var fileSelectedPath = binding.NewString()   // binding untuk path file
// binding declarasi end

func header() *fyne.Container {
	judul := canvas.NewText("Image View", color.White)
	return container.New(layout.NewHBoxLayout(), judul, layout.NewSpacer(), judul)

}

// ini adalah total lebar dari setiap item untuk di satukan menjadi
var currX float32
var currY float32

// sidebar yang di sebelah kiri
func sidebar() *fyne.Container {

	// setiap tombol ini nantinya akan meng list image dengan extensi tertentu
	// tombol img
	btnImgPpn := widget.NewButton("ppn", func() {
		log.Println("ppn clink")
		isContent.Set(2)
	})

	btnImgJpg := widget.NewButtonWithIcon("jpg and Png", theme.ColorChromaticIcon(), func() {
		log.Println("jpg clink")
		isContent.Set(3)

	})
	// btn1 := widget.NewButton("ppn", func() {
	// 	log.Println("ppn clink")
	// 	isContent.Set(2)
	// })

	var sidebarContainer = container.New(layout.NewVBoxLayout(), btnImgPpn, btnImgJpg)

	return sidebarContainer

}

// tampilkan content yang di selected berdasarkan, menu di sidebar
func content(mainWindow fyne.Window) *fyne.Container {

	// box yang menampung semua content di sebelah kiri
	contentContainer := container.NewVBox()

	// inisialisais urutan execute by binding || daftar di sini semua
	var grubContents = map[int]*fyne.Container{
		// 2: PpmViewer(),
		3: PngJpgViewer(currX, currY, fileSelectedPath, mainWindow),
	}

	bindingNow, err := isContent.Get()
	if err != nil {
		log.Println("gagal mendaptkan binding")
	}

	UpdateContent(bindingNow, grubContents, contentContainer)

	// Listener otomatis jalan saat binding berubah
	isContent.AddListener(binding.NewDataListener(func() {
		bindingNow, err := isContent.Get()
		if err != nil {
			log.Println("gagal mendaptkan binding")
		}
		UpdateContent(bindingNow, grubContents, contentContainer)
	}))

	return contentContainer

}

func PageOne(mainWindow fyne.Window) *fyne.Container {

	header := header()
	sidebar := sidebar()
	// atur ukuean awal
	// nantik jika ada con[onent lain maka Tambah juga hingga mendapatkan ukuran tetap
	currX = sidebar.Size().Width // + other ...
	currY = header.Size().Height

	contents := container.NewBorder(nil, nil, sidebar, nil, content(mainWindow))
	contents.Resize(fyne.NewSize(700, 600))

	layoutOne := container.NewBorder(header, nil, nil, nil, contents)

	return layoutOne

}
