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

// ReplicasView displays a list of replicas for a revision
type ReplicasView struct {
	app          *app.App
	containerApp *model.ContainerApp
	revisionName string
	table        *tview.Table
	replicas     []string
	flex         *tview.Flex
}

// NewReplicasView creates a new replicas view
func NewReplicasView(a *app.App, containerApp *model.ContainerApp, revisionName string) *ReplicasView {
	v := &ReplicasView{
		app:          a,
		containerApp: containerApp,
		revisionName: revisionName,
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
func (v *ReplicasView) setupTable() {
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
			v.selectReplica()
			return nil
		}
		return event
	})

	// Set up header
	v.renderHeader()
}

// setupLayout creates the flex layout
func (v *ReplicasView) setupLayout() {
	title := tview.NewTextView().
		SetText(fmt.Sprintf("[green]Replicas for: %s[-]", v.revisionName)).
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)

	v.flex.SetDirection(tview.FlexRow).
		AddItem(title, 1, 0, false).
		AddItem(v.table, 0, 1, true)
}

// renderHeader renders the table header
func (v *ReplicasView) renderHeader() {
	headers := []string{"REPLICA NAME"}
	for i, header := range headers {
		cell := tview.NewTableCell(header).
			SetTextColor(tcell.ColorYellow).
			SetAlign(tview.AlignLeft).
			SetSelectable(false).
			SetExpansion(1)
		v.table.SetCell(0, i, cell)
	}
}

// refresh fetches and displays replicas
func (v *ReplicasView) refresh() {
	v.app.SetStatus("[yellow]Loading replicas...[-]")

	client := v.app.GetAzureClient()
	if client == nil {
		v.app.ShowError("Azure client not initialized")
		return
	}

	ctx, cancel := context.WithTimeout(v.app.GetContext(), 30*time.Second)
	defer cancel()

	replicas, err := client.ListReplicas(ctx, v.containerApp.ResourceGroup, v.containerApp.Name, v.revisionName)
	if err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to list replicas: %v", err))
		return
	}

	v.replicas = replicas
	v.renderReplicas()

	status := fmt.Sprintf("[green]✓[-] Loaded %d replicas | [yellow]?[-] help | [yellow]q[-] back", len(v.replicas))
	v.app.SetStatus(status)
}

// renderReplicas renders the replicas in the table
func (v *ReplicasView) renderReplicas() {
	v.app.GetTViewApp().QueueUpdateDraw(func() {
		// Clear existing rows (keep header)
		for i := v.table.GetRowCount() - 1; i > 0; i-- {
			v.table.RemoveRow(i)
		}

		// Add rows
		for i, replicaName := range v.replicas {
			row := i + 1

			cell := tview.NewTableCell(replicaName).
				SetTextColor(tcell.ColorWhite).
				SetAlign(tview.AlignLeft).
				SetExpansion(1)
			v.table.SetCell(row, 0, cell)
		}

		if len(v.replicas) > 0 {
			v.table.Select(1, 0)
		}
	})
}

// selectReplica selects a replica and shows containers
func (v *ReplicasView) selectReplica() {
	row, _ := v.table.GetSelection()
	if row <= 0 || row > len(v.replicas) {
		return
	}

	replicaName := v.replicas[row-1]
	containersView := NewContainersView(v.app, v.containerApp, v.revisionName, replicaName)
	v.app.GetPages().AddPage("containers", containersView.GetPrimitive(), true, true)
}

// showHelp shows the help dialog
func (v *ReplicasView) showHelp() {
	helpText := `Replicas View - Keybindings:

  Navigation:
    ↑/↓         Navigate up/down
    Enter       Select replica (show containers)
    Esc/q       Go back

  Actions:
    r           Refresh list

  General:
    ?           Show this help

Note: Press Esc or q to close this dialog`

	v.app.ShowHelp("Replicas Help", helpText)
}

// close closes the replicas view
func (v *ReplicasView) close() {
	v.app.GetPages().RemovePage("replicas")
}

// GetPrimitive returns the primitive for this view
func (v *ReplicasView) GetPrimitive() tview.Primitive {
	return v.flex
}
