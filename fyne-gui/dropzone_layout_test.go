package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// TestExtractTopContentGeometry prints the window-absolute geometry of every
// object in the Extract tab so layout bugs (full-width drop zones, content
// drawn offset from its layout slot) can be read off directly instead of
// guessed from screenshots.
func TestExtractTopContentGeometry(t *testing.T) {
	a := test.NewApp()
	w := test.NewWindow(nil)
	defer w.Close()

	content, _ := createExtractSubtitlesTab(w, a)
	w.SetContent(content)
	w.Resize(fyne.NewSize(1600, 1000))

	type row struct {
		name string
		pos  fyne.Position
		size fyne.Size
	}
	var rows []row

	var walk func(objs []fyne.CanvasObject, off fyne.Position, depth int)
	walk = func(objs []fyne.CanvasObject, off fyne.Position, depth int) {
		for _, o := range objs {
			switch v := o.(type) {
			case *fyne.Container:
				walk(v.Objects, off.Add(v.Position()), depth+1)
			case *FileDropArea:
				p := off.Add(v.Position())
				rows = append(rows, row{"FileDropArea@" + nameOf(v), p, v.Size()})
				// renderer object (content stack) and its rect
				cp := off.Add(v.Position()).Add(v.content.Position())
				rows = append(rows, row{"  content@" + nameOf(v), cp, v.content.Size()})
				rp := cp.Add(v.rect.Position())
				rows = append(rows, row{"    rect@" + nameOf(v), rp, v.rect.Size()})
			default:
				rows = append(rows, row{nameOf(o), off.Add(o.Position()), o.Size()})
			}
		}
	}
	walk(content.Objects, fyne.NewPos(0, 0), 0)

	for _, r := range rows {
		if r.size.Width > 0 || r.size.Height > 0 {
			t.Logf("%-28s pos=(%6.0f,%6.0f) size=(%6.0f,%4.0f)", r.name, r.pos.X, r.pos.Y, r.size.Width, r.size.Height)
		}
	}

	// Regression assertions for the two 2026-12-27 screenshot bugs: the grey
	// zone was drawn a full slot below its layout position (FileDropArea moved
	// its content stack on top of the position the driver already applies to
	// renderer objects) and stretched edge-to-edge because a VBox resizes
	// every child to the container width.
	var zone *FileDropArea
	var findZone func(objs []fyne.CanvasObject)
	findZone = func(objs []fyne.CanvasObject) {
		for _, o := range objs {
			switch v := o.(type) {
			case *fyne.Container:
				findZone(v.Objects)
			case *FileDropArea:
				zone = v
			}
		}
	}
	findZone(content.Objects)
	if zone == nil {
		t.Fatal("no FileDropArea in the Extract tab")
	}
	if zone.content.Position() != (fyne.Position{}) {
		t.Errorf("content stack offset %v: driver already applies the widget position, a manual move doubles it", zone.content.Position())
	}
	if zone.Size().Width > 400 {
		t.Errorf("drop zone stretched to %.0f px; it should stay compact inside its HBox+spacer", zone.Size().Width)
	}
}

func nameOf(o fyne.CanvasObject) string {
	switch v := o.(type) {
	case *FileDropArea:
		return "zone"
	case *widget.Label:
		if v.Text != "" {
			return "label:" + v.Text[:min(len(v.Text), 24)]
		}
		return "label:"
	case *widget.Button:
		return "btn:" + v.Text[:min(len(v.Text), 20)]
	}
	return ""
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
