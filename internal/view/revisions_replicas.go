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

// ReplicaInfo holds information about a replica and its revision
type ReplicaInfo struct {
	ReplicaName  string
	RevisionName string
	ContainerApp string
}

// RevisionsReplicasView displays a combined list of revisions and replicas
type RevisionsReplicasView struct {
	app          *app.App
	containerApp *model.ContainerApp
	table        *tview.Table
	replicas     []ReplicaInfo
	flex         *tview.Flex
}

// NewRevisionsReplicasView creates a new combined revisions/replicas view
func NewRevisionsReplicasView(a *app.App, containerApp *model.ContainerApp) *RevisionsReplicasView {
	v := &RevisionsReplicasView{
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
func (v *RevisionsReplicasView) setupTable() {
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
		case tcell.KeyCtrlR:
			v.restartRevision()
			return nil
		}
		return event
	})

	// Set up header
	v.renderHeader()
}

// setupLayout creates the flex layout
func (v *RevisionsReplicasView) setupLayout() {
	title := tview.NewTextView().
		SetText(fmt.Sprintf("[green]Replicas for: %s[-]", v.containerApp.Name)).
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)

	v.flex.SetDirection(tview.FlexRow).
		AddItem(title, 1, 0, false).
		AddItem(v.table, 0, 1, true)
}

// renderHeader renders the table header
func (v *RevisionsReplicasView) renderHeader() {
	headers := []string{"REPLICA", "REVISION", "CONTAINER APP"}
	for i, header := range headers {
		cell := tview.NewTableCell(header).
			SetTextColor(tcell.ColorYellow).
			SetAlign(tview.AlignLeft).
			SetSelectable(false).
			SetExpansion(1)
		v.table.SetCell(0, i, cell)
	}
}

// refresh fetches and displays revisions and replicas
func (v *RevisionsReplicasView) refresh() {
	v.app.SetStatus("[yellow]Loading revisions and replicas...[-]")

	client := v.app.GetAzureClient()
	if client == nil {
		v.app.ShowError("Azure client not initialized")
		return
	}

	ctx, cancel := context.WithTimeout(v.app.GetContext(), 30*time.Second)
	defer cancel()

	// Get revisions first
	revisions, err := client.ListRevisions(ctx, v.containerApp.ResourceGroup, v.containerApp.Name)
	if err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to list revisions: %v", err))
		return
	}

	// For each revision, get replicas
	v.replicas = []ReplicaInfo{}
	for _, revision := range revisions {
		if revision.Name == nil {
			continue
		}

		replicas, err := client.ListReplicas(ctx, v.containerApp.ResourceGroup, v.containerApp.Name, *revision.Name)
		if err != nil {
			v.app.ShowError(fmt.Sprintf("Failed to list replicas for revision %s: %v", *revision.Name, err))
			continue
		}

		for _, replicaName := range replicas {
			v.replicas = append(v.replicas, ReplicaInfo{
				ReplicaName:  replicaName,
				RevisionName: *revision.Name,
				ContainerApp: v.containerApp.Name,
			})
		}
	}

	v.renderReplicas()

	status := fmt.Sprintf("[green]✓[-] Loaded %d revisions, %d replicas | [yellow]?[-] help | [yellow]q[-] back", len(revisions), len(v.replicas))
	v.app.SetStatus(status)
}

// renderReplicas renders the replicas in the table
func (v *RevisionsReplicasView) renderReplicas() {
	v.app.GetTViewApp().QueueUpdateDraw(func() {
		// Clear existing rows (keep header)
		for i := v.table.GetRowCount() - 1; i > 0; i-- {
			v.table.RemoveRow(i)
		}

		// Add rows
		for i, replica := range v.replicas {
			row := i + 1

			// Replica name
			replicaCell := tview.NewTableCell(replica.ReplicaName).
				SetTextColor(tcell.ColorWhite).
				SetAlign(tview.AlignLeft).
				SetExpansion(1)
			v.table.SetCell(row, 0, replicaCell)

			// Revision name
			revisionCell := tview.NewTableCell(replica.RevisionName).
				SetTextColor(tcell.ColorDarkCyan).
				SetAlign(tview.AlignLeft).
				SetExpansion(1)
			v.table.SetCell(row, 1, revisionCell)

			// Container app name
			appCell := tview.NewTableCell(replica.ContainerApp).
				SetTextColor(tcell.ColorGreen).
				SetAlign(tview.AlignLeft).
				SetExpansion(1)
			v.table.SetCell(row, 2, appCell)
		}

		if len(v.replicas) > 0 {
			v.table.Select(1, 0)
		}
	})
}

// selectReplica selects a replica and shows containers
func (v *RevisionsReplicasView) selectReplica() {
	row, _ := v.table.GetSelection()
	if row <= 0 || row > len(v.replicas) {
		return
	}

	replica := v.replicas[row-1]
	containersView := NewContainersView(v.app, v.containerApp, replica.RevisionName, replica.ReplicaName)
	v.app.GetPages().AddPage("containers", containersView.GetPrimitive(), true, true)
}

// restartRevision restarts the selected revision
func (v *RevisionsReplicasView) restartRevision() {
	row, _ := v.table.GetSelection()
	if row <= 0 || row > len(v.replicas) {
		return
	}

	replica := v.replicas[row-1]
	message := fmt.Sprintf("Are you sure you want to restart revision '%s'?", replica.RevisionName)
	v.app.ShowConfirm(message, func() {
		go v.performRestart(replica.RevisionName)
	})
}

// performRestart performs the actual revision restart
func (v *RevisionsReplicasView) performRestart(revisionName string) {
	v.app.SetStatus(fmt.Sprintf("[yellow]Restarting revision %s...[-]", revisionName))

	client := v.app.GetAzureClient()
	ctx, cancel := context.WithTimeout(v.app.GetContext(), 2*time.Minute)
	defer cancel()

	if err := client.RestartRevision(ctx, v.containerApp.ResourceGroup, v.containerApp.Name, revisionName); err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to restart revision: %v", err))
		return
	}

	v.app.ShowInfo("Success", fmt.Sprintf("Revision '%s' restarted successfully", revisionName))
	v.refresh()
}

// showHelp shows the help dialog
func (v *RevisionsReplicasView) showHelp() {
	helpText := `Revisions & Replicas View - Keybindings:

  Navigation:
    ↑/↓         Navigate up/down
    Enter       Select replica (show containers)
    Esc/q       Go back

  Actions:
    r           Refresh list
    Ctrl+R      Restart revision

  General:
    ?           Show this help

Note: Press Esc or q to close this dialog`

	v.app.ShowHelp("Revisions & Replicas Help", helpText)
}

// close closes the view
func (v *RevisionsReplicasView) close() {
	v.app.GetPages().RemovePage("revisions_replicas")
}

// GetPrimitive returns the primitive for this view
func (v *RevisionsReplicasView) GetPrimitive() tview.Primitive {
	return v.flex
}
