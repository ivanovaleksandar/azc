package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// SimpleDialog is a basic dialog that closes on any key
type SimpleDialog struct {
	*tview.Box
	text      string
	onClose   func()
}

// NewSimpleDialog creates a new simple dialog
func NewSimpleDialog(text string, onClose func()) *SimpleDialog {
	d := &SimpleDialog{
		Box:     tview.NewBox(),
		text:    text,
		onClose: onClose,
	}

	d.SetBorder(true)
	d.SetTitle(" Press any key to close ")
	d.SetBorderColor(tcell.ColorYellow)

	// Capture ANY key and close
	d.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if d.onClose != nil {
			d.onClose()
		}
		return nil // Always consume the event
	})

	// Draw the text centered
	d.SetDrawFunc(func(screen tcell.Screen, x, y, width, height int) (int, int, int, int) {
		// First, let the Box draw itself (border, background, etc.)
		d.Box.DrawForSubclass(screen, d)

		// Get the inner rectangle after the box is drawn
		x, y, width, height = d.Box.GetInnerRect()

		// Word wrap and draw text
		lines := tview.WordWrap(d.text, width-2)
		startY := y + (height-len(lines))/2

		for i, line := range lines {
			if startY+i >= y && startY+i < y+height {
				tview.Print(screen, line, x+1, startY+i, width-2, tview.AlignCenter, tcell.ColorWhite)
			}
		}

		return x, y, width, height
	})

	return d
}

// GetText returns the dialog text
func (d *SimpleDialog) GetText() string {
	return d.text
}

// SetText updates the dialog text
func (d *SimpleDialog) SetText(text string) *SimpleDialog {
	d.text = text
	return d
}
