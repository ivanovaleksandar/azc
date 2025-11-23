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

// ContainersView displays a list of containers in a replica
type ContainersView struct {
	app          *app.App
	containerApp *model.ContainerApp
	revisionName string
	replicaName  string
	table        *tview.Table
	containers   []string
	flex         *tview.Flex
}

// NewContainersView creates a new containers view
func NewContainersView(a *app.App, containerApp *model.ContainerApp, revisionName, replicaName string) *ContainersView {
	v := &ContainersView{
		app:          a,
		containerApp: containerApp,
		revisionName: revisionName,
		replicaName:  replicaName,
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
func (v *ContainersView) setupTable() {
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
			case 's':
				v.openShell()
				return nil
			case '?':
				v.showHelp()
				return nil
			}
		case tcell.KeyEnter:
			v.showLogs()
			return nil
		}
		return event
	})

	// Set up header
	v.renderHeader()
}

// setupLayout creates the flex layout
func (v *ContainersView) setupLayout() {
	title := tview.NewTextView().
		SetText(fmt.Sprintf("[green]Containers in: %s[-]", v.replicaName)).
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)

	v.flex.SetDirection(tview.FlexRow).
		AddItem(title, 1, 0, false).
		AddItem(v.table, 0, 1, true)
}

// renderHeader renders the table header
func (v *ContainersView) renderHeader() {
	headers := []string{"CONTAINER NAME"}
	for i, header := range headers {
		cell := tview.NewTableCell(header).
			SetTextColor(tcell.ColorYellow).
			SetAlign(tview.AlignLeft).
			SetSelectable(false).
			SetExpansion(1)
		v.table.SetCell(0, i, cell)
	}
}

// refresh fetches and displays containers
func (v *ContainersView) refresh() {
	v.app.SetStatus("[yellow]Loading containers...[-]")

	client := v.app.GetAzureClient()
	if client == nil {
		v.app.ShowError("Azure client not initialized")
		return
	}

	ctx, cancel := context.WithTimeout(v.app.GetContext(), 30*time.Second)
	defer cancel()

	containers, err := client.GetContainerNames(ctx, v.containerApp.ResourceGroup, v.containerApp.Name)
	if err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to list containers: %v", err))
		return
	}

	v.containers = containers
	v.renderContainers()

	status := fmt.Sprintf("[green]✓[-] Loaded %d containers | [yellow]?[-] help | [yellow]q[-] back", len(v.containers))
	v.app.SetStatus(status)
}

// renderContainers renders the containers in the table
func (v *ContainersView) renderContainers() {
	v.app.GetTViewApp().QueueUpdateDraw(func() {
		// Clear existing rows (keep header)
		for i := v.table.GetRowCount() - 1; i > 0; i-- {
			v.table.RemoveRow(i)
		}

		// Add rows
		for i, containerName := range v.containers {
			row := i + 1

			cell := tview.NewTableCell(containerName).
				SetTextColor(tcell.ColorWhite).
				SetAlign(tview.AlignLeft).
				SetExpansion(1)
			v.table.SetCell(row, 0, cell)
		}

		if len(v.containers) > 0 {
			v.table.Select(1, 0)
		}
	})
}

// showLogs shows logs for the selected container
func (v *ContainersView) showLogs() {
	row, _ := v.table.GetSelection()
	if row <= 0 || row > len(v.containers) {
		return
	}

	containerName := v.containers[row-1]

	logView := NewLogsView(v.app, v.containerApp, v.revisionName, v.replicaName, containerName)
	v.app.GetPages().AddPage("logs", logView.GetPrimitive(), true, true)
	logView.Start()
}

// openShell opens a shell into the selected container
func (v *ContainersView) openShell() {
	row, _ := v.table.GetSelection()
	if row <= 0 || row > len(v.containers) {
		return
	}

	containerName := v.containers[row-1]

	// Suspend the TUI application
	v.app.GetTViewApp().Suspend(func() {
		client := v.app.GetAzureClient()
		if client == nil {
			fmt.Println("Error: Azure client not initialized")
			fmt.Println("Press Enter to continue...")
			fmt.Scanln()
			return
		}

		fmt.Printf("Opening shell in container: %s\n", containerName)
		fmt.Printf("Container App: %s\n", v.containerApp.Name)
		fmt.Printf("Revision: %s\n", v.revisionName)
		fmt.Printf("Replica: %s\n", v.replicaName)
		fmt.Println()

		err := client.ExecIntoContainer(
			context.Background(),
			v.containerApp.ResourceGroup,
			v.containerApp.Name,
			containerName,
			v.revisionName,
			v.replicaName,
		)

		if err != nil {
			fmt.Printf("\nError executing shell: %v\n", err)
			fmt.Println("Press Enter to continue...")
			fmt.Scanln()
		}
	})
}

// showHelp shows the help dialog
func (v *ContainersView) showHelp() {
	helpText := `Containers View - Keybindings:

  Navigation:
    ↑/↓         Navigate up/down
    Enter       Show logs for container
    Esc/q       Go back

  Actions:
    r           Refresh list
    s           Open shell in container

  General:
    ?           Show this help

Note: Press Esc or q to close this dialog`

	v.app.ShowHelp("Containers Help", helpText)
}

// close closes the containers view
func (v *ContainersView) close() {
	v.app.GetPages().RemovePage("containers")
}

// GetPrimitive returns the primitive for this view
func (v *ContainersView) GetPrimitive() tview.Primitive {
	return v.flex
}
