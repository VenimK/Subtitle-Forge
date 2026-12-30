package main

import (
	"image/color"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// FileDropArea is a custom widget that supports drag and drop for files
type FileDropArea struct {
	widget.BaseWidget
	rect       *canvas.Rectangle
	descLabel  *widget.Label
	fileLabel  *widget.Label
	content    *fyne.Container
	extensions []string
	onDropped  func(string)
	minWidth   float32
}

// dropZoneBaseColor tints the zone with a faint overlay of the theme's
// foreground colour, so it reads as a muted band on dark themes and a muted
// shade on light ones instead of a fixed grey.
func dropZoneBaseColor() color.NRGBA {
	r, g, b, _ := theme.Color(theme.ColorNameForeground).RGBA()
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: 26}
}

// NewFileDropArea creates a new file drop area widget
func NewFileDropArea(description string, extensions []string, onDropped func(string)) *FileDropArea {
	dropArea := &FileDropArea{
		extensions: extensions,
		onDropped:  onDropped,
	}

	dropArea.ExtendBaseWidget(dropArea)

	// Create visual elements
	dropArea.rect = canvas.NewRectangle(dropZoneBaseColor())
	dropArea.descLabel = widget.NewLabel(description)
	dropArea.descLabel.Alignment = fyne.TextAlignCenter
	dropArea.fileLabel = widget.NewLabel("Drop file here")
	dropArea.fileLabel.Alignment = fyne.TextAlignCenter

	// Create layout
	dropArea.content = container.NewStack(
		dropArea.rect,
		container.NewVBox(
			dropArea.descLabel,
			dropArea.fileLabel,
		),
	)

	return dropArea
}

// CreateRenderer implements fyne.Widget
func (d *FileDropArea) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(d.content)
}

// SetMinWidth sets the zone's minimum width. Because a VBox stretches every
// child to the full container width, callers that want a compact zone should
// also wrap the area in an HBox with a spacer; the HBox then honours this
// width. The height is always the content's natural height (the two labels).
func (d *FileDropArea) SetMinWidth(width float32) {
	d.minWidth = width
}

// MinSize returns the minimum size of the widget, never narrower than the
// width passed to SetMinWidth.
func (d *FileDropArea) MinSize() fyne.Size {
	content := d.content.MinSize()
	return fyne.NewSize(fyne.Max(d.minWidth, content.Width), content.Height)
}

// DragEnter implements desktop.Hoverable
func (d *FileDropArea) DragEnter() {
	d.rect.FillColor = color.NRGBA{R: 100, G: 200, B: 100, A: 100}
	d.rect.Refresh()
}

// DragLeave implements desktop.Hoverable
func (d *FileDropArea) DragLeave() {
	d.rect.FillColor = dropZoneBaseColor()
	d.rect.Refresh()
}

// AcceptDroppedFiles implements fyne.DroppableFiles
func (d *FileDropArea) AcceptDroppedFiles() bool {
	return true
}

// DropFile implements fyne.DroppableFiles
func (d *FileDropArea) DropFile(file fyne.URIReadCloser) {
	if file == nil {
		return
	}

	path := file.URI().Path()
	file.Close() // Close the file as we only need the path

	// Check if it has a valid extension
	ext := strings.ToLower(filepath.Ext(path))
	valid := false
	for _, validExt := range d.extensions {
		if ext == validExt {
			valid = true
			break
		}
	}

	if valid {
		d.fileLabel.SetText(filepath.Base(path))
		if d.onDropped != nil {
			d.onDropped(path)
		}
	} else {
		d.fileLabel.SetText("Invalid file type")
	}
}

// MouseIn implements desktop.Hoverable
func (d *FileDropArea) MouseIn(*desktop.MouseEvent) {
	// Optional hover effect
}

// MouseOut implements desktop.Hoverable
func (d *FileDropArea) MouseOut() {
	// Optional hover effect
}

// MouseMoved implements desktop.Hoverable
func (d *FileDropArea) MouseMoved(*desktop.MouseEvent) {
	// Optional hover effect
}

// Ensure our widget implements the necessary interfaces
var _ fyne.Widget = (*FileDropArea)(nil)
var _ fyne.Draggable = (*FileDropArea)(nil)
var _ desktop.Hoverable = (*FileDropArea)(nil)

// Dragged implements fyne.Draggable
func (d *FileDropArea) Dragged(e *fyne.DragEvent) {
	// Not used for file drop areas
}

// DragEnd implements fyne.Draggable
func (d *FileDropArea) DragEnd() {
	// Not used for file drop areas
}
