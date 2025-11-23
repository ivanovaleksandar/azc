package view

import (
	"context"
	"fmt"
	"time"

	"github.com/azc/internal/app"
	"github.com/azc/internal/model"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// RevisionsView displays a list of revisions for a container app
type RevisionsView struct {
	app          *app.App
	containerApp *model.ContainerApp
	table        *tview.Table
	revisions    []string
	flex         *tview.Flex
}

// NewRevisionsView creates a new revisions view
func NewRevisionsView(a *app.App, containerApp *model.ContainerApp) *RevisionsView {
	v := &RevisionsView{
		app:          a,
		containerApp: containerApp,
		table:        tview.NewTable(),
		flex:         tview.NewFlex(),
	}

	v.setupTable()
	v.setupLayout()

	// Schedule initial refresh
	go func() {
		time.Sleep(100 * time.Millisecond)
		v.refresh()
	}()

	return v
}

// setupTable configures the table
func (v *RevisionsView) setupTable() {
	v.table.
		SetBorders(false).
		SetSelectable(true, false).
		SetFixed(1, 0).
		SetSelectedStyle(tcell.StyleDefault.Background(tcell.ColorDarkCyan).Foreground(tcell.ColorWhite))

	// Set up key bindings
	v.table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if v.app.IsDialogOpen() {
			return event
		}

		switch event.Key() {
		case tcell.KeyEsc:
			v.close()
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case 'q':
				v.close()
				return nil
			case 'r':
				go v.refresh()
				return nil
			case '?':
				v.showHelp()
				return nil
			}
		case tcell.KeyEnter:
			v.selectRevision()
			return nil
		}
		return event
	})

	// Set up header
	v.renderHeader()
}

// setupLayout creates the flex layout
func (v *RevisionsView) setupLayout() {
	title := tview.NewTextView().
		SetText(fmt.Sprintf("[green]Revisions for: %s[-]", v.containerApp.Name)).
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)

	v.flex.SetDirection(tview.FlexRow).
		AddItem(title, 1, 0, false).
		AddItem(v.table, 0, 1, true)
}

// renderHeader renders the table header
func (v *RevisionsView) renderHeader() {
	headers := []string{"REVISION NAME"}
	for i, header := range headers {
		cell := tview.NewTableCell(header).
			SetTextColor(tcell.ColorYellow).
			SetAlign(tview.AlignLeft).
			SetSelectable(false).
			SetExpansion(1)
		v.table.SetCell(0, i, cell)
	}
}

// refresh fetches and displays revisions
func (v *RevisionsView) refresh() {
	v.app.SetStatus("[yellow]Loading revisions...[-]")

	client := v.app.GetAzureClient()
	if client == nil {
		v.app.ShowError("Azure client not initialized")
		return
	}

	ctx, cancel := context.WithTimeout(v.app.GetContext(), 30*time.Second)
	defer cancel()

	revisions, err := client.ListRevisions(ctx, v.containerApp.ResourceGroup, v.containerApp.Name)
	if err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to list revisions: %v", err))
		return
	}

	v.revisions = []string{}
	for _, rev := range revisions {
		if rev.Name != nil {
			v.revisions = append(v.revisions, *rev.Name)
		}
	}

	v.renderRevisions()

	status := fmt.Sprintf("[green]✓[-] Loaded %d revisions | [yellow]?[-] help | [yellow]q[-] back", len(v.revisions))
	v.app.SetStatus(status)
}

// renderRevisions renders the revisions in the table
func (v *RevisionsView) renderRevisions() {
	v.app.GetTViewApp().QueueUpdateDraw(func() {
		// Clear existing rows (keep header)
		for i := v.table.GetRowCount() - 1; i > 0; i-- {
			v.table.RemoveRow(i)
		}

		// Add rows
		for i, revisionName := range v.revisions {
			row := i + 1

			cell := tview.NewTableCell(revisionName).
				SetTextColor(tcell.ColorWhite).
				SetAlign(tview.AlignLeft).
				SetExpansion(1)
			v.table.SetCell(row, 0, cell)
		}

		if len(v.revisions) > 0 {
			v.table.Select(1, 0)
		}
	})
}

// selectRevision selects a revision and shows replicas
func (v *RevisionsView) selectRevision() {
	row, _ := v.table.GetSelection()
	if row <= 0 || row > len(v.revisions) {
		return
	}

	revisionName := v.revisions[row-1]
	replicasView := NewReplicasView(v.app, v.containerApp, revisionName)
	v.app.GetPages().AddPage("replicas", replicasView.GetPrimitive(), true, true)
}

// showHelp shows the help dialog
func (v *RevisionsView) showHelp() {
	helpText := `Revisions View - Keybindings:

  Navigation:
    ↑/↓         Navigate up/down
    Enter       Select revision (show replicas)
    Esc/q       Go back

  Actions:
    r           Refresh list

  General:
    ?           Show this help

Note: Press Esc or q to close this dialog`

	v.app.ShowHelp("Revisions Help", helpText)
}

// close closes the revisions view
func (v *RevisionsView) close() {
	v.app.GetPages().RemovePage("revisions")
}

// GetPrimitive returns the primitive for this view
func (v *RevisionsView) GetPrimitive() tview.Primitive {
	return v.flex
}
