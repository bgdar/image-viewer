package page1

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// function untuk update content selected
func UpdateContent(index int, grubContents map[int]*fyne.Container, contentContainer *fyne.Container) {
	if view, ok := grubContents[index]; ok {
		contentContainer.Objects = []fyne.CanvasObject{view}

	} else {
		contentContainer.Objects = []fyne.CanvasObject{
			widget.NewLabel("Content tidak ada "),
		}
	}
	contentContainer.Refresh()

}
