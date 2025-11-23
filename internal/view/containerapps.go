package view

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/azc/internal/app"
	"github.com/azc/internal/model"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// ContainerAppsView displays a list of container apps
type ContainerAppsView struct {
	app       *app.App
	table     *tview.Table
	apps      []*model.ContainerApp
	filterStr string
	flex      *tview.Flex
}

// NewContainerAppsView creates a new container apps view
func NewContainerAppsView(a *app.App) *ContainerAppsView {
	v := &ContainerAppsView{
		app:   a,
		table: tview.NewTable(),
		flex:  tview.NewFlex(),
	}

	v.setupTable()
	v.setupLayout()

	// Schedule initial refresh to run after the application starts
	// Small delay to ensure the app event loop is running
	go func() {
		time.Sleep(100 * time.Millisecond)
		v.refresh()
	}()

	return v
}

// setupTable configures the table
func (v *ContainerAppsView) setupTable() {
	v.table.
		SetBorders(false).
		SetSelectable(true, false).
		SetFixed(1, 0).
		SetSelectedStyle(tcell.StyleDefault.Background(tcell.ColorDarkCyan).Foreground(tcell.ColorWhite))

	// Set up key bindings
	v.table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		// If a dialog is open, don't process input here (let dialog handle it)
		if v.app.IsDialogOpen() {
			return event
		}

		switch event.Key() {
		case tcell.KeyRune:
			switch event.Rune() {
			case 'q':
				v.app.Stop()
				return nil
			case 'r':
				go v.refresh()
				return nil
			// case 'd':
			// 	v.deleteSelected()
			// 	return nil
			case 'i':
				v.showDetails()
				return nil
			case 'c':
				v.showSubscriptions()
				return nil
			case '/':
				v.startFilter()
				return nil
			case '?':
				v.showHelp()
				return nil
			}
		case tcell.KeyEnter:
			v.showRevisions()
			return nil
		case tcell.KeyEsc:
			if v.filterStr != "" {
				v.filterStr = ""
				v.refresh()
			}
			return nil
		case tcell.KeyCtrlR:
			v.restartSelected()
			return nil
		case tcell.KeyCtrlS:
			v.stopSelected()
			return nil
		}
		return event
	})

	// Set up header
	v.renderHeader()
}

// setupLayout creates the flex layout
func (v *ContainerAppsView) setupLayout() {
	title := tview.NewTextView().
		SetText("[green]Container Apps[-]").
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)

	v.flex.SetDirection(tview.FlexRow).
		AddItem(title, 1, 0, false).
		AddItem(v.table, 0, 1, true)
}

// renderHeader renders the table header
func (v *ContainerAppsView) renderHeader() {
	headers := []string{"NAME", "RESOURCE GROUP", "LOCATION", "STATUS", "FQDN", "INGRESS", "REVISIONS", "IMAGE"}
	for i, header := range headers {
		cell := tview.NewTableCell(header).
			SetTextColor(tcell.ColorYellow).
			SetAlign(tview.AlignLeft).
			SetSelectable(false).
			SetExpansion(1)
		v.table.SetCell(0, i, cell)
	}
}

// refresh fetches and displays container apps
func (v *ContainerAppsView) refresh() {
	v.app.SetStatus("[yellow]Refreshing...[-]")

	client := v.app.GetAzureClient()
	if client == nil {
		v.app.ShowError("Azure client not initialized")
		return
	}

	ctx, cancel := context.WithTimeout(v.app.GetContext(), 30*time.Second)
	defer cancel()

	// Get current context
	currentCtx := v.app.GetConfig().GetCurrentContext()
	if currentCtx == nil {
		v.app.ShowError("No context selected")
		return
	}

	var apps []*model.ContainerApp
	var err error

	// List apps based on whether resource group is specified
	if currentCtx.ResourceGroup != "" {
		azureApps, listErr := client.ListContainerApps(ctx, currentCtx.ResourceGroup)
		if listErr != nil {
			err = listErr
		} else {
			for _, app := range azureApps {
				apps = append(apps, model.ContainerAppFromAzure(app))
			}
		}
	} else {
		azureApps, listErr := client.ListAllContainerApps(ctx)
		if listErr != nil {
			err = listErr
		} else {
			for _, app := range azureApps {
				apps = append(apps, model.ContainerAppFromAzure(app))
			}
		}
	}

	if err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to list container apps: %v", err))
		return
	}

	v.apps = apps
	v.renderApps()

	status := fmt.Sprintf("[green]✓[-] Loaded %d container apps | [yellow]?[-] help | [yellow]q[-] quit", len(apps))
	v.app.SetStatus(status)
}

// renderApps renders the apps in the table
func (v *ContainerAppsView) renderApps() {
	v.app.GetTViewApp().QueueUpdateDraw(func() {
		// Clear existing rows (keep header)
		for i := v.table.GetRowCount() - 1; i > 0; i-- {
			v.table.RemoveRow(i)
		}

		// Filter apps if filter string is set
		filteredApps := v.apps
		if v.filterStr != "" {
			filteredApps = []*model.ContainerApp{}
			for _, app := range v.apps {
				if strings.Contains(strings.ToLower(app.Name), strings.ToLower(v.filterStr)) ||
					strings.Contains(strings.ToLower(app.ResourceGroup), strings.ToLower(v.filterStr)) {
					filteredApps = append(filteredApps, app)
				}
			}
		}

		// Add rows
		for i, app := range filteredApps {
			row := i + 1

			ingressStatus := "No"
			if app.IngressEnabled {
				if app.IngressExternal {
					ingressStatus = "External"
				} else {
					ingressStatus = "Internal"
				}
			}

			cells := []string{
				app.Name,
				app.ResourceGroup,
				app.Location,
				app.Status,
				app.FQDN,
				ingressStatus,
				fmt.Sprintf("%d", app.ActiveRevisions),
				truncate(app.Image, 40),
			}

			for col, text := range cells {
				color := tcell.ColorWhite
				if app.Status == "Succeeded" {
					color = tcell.ColorGreen
				} else if app.Status == "Failed" {
					color = tcell.ColorRed
				}

				cell := tview.NewTableCell(text).
					SetTextColor(color).
					SetAlign(tview.AlignLeft).
					SetExpansion(1)
				v.table.SetCell(row, col, cell)
			}
		}

		if len(filteredApps) > 0 {
			v.table.Select(1, 0)
		}
	})
}

// getSelectedApp returns the currently selected app
func (v *ContainerAppsView) getSelectedApp() *model.ContainerApp {
	row, _ := v.table.GetSelection()
	if row <= 0 || row > len(v.apps) {
		return nil
	}
	return v.apps[row-1]
}

// showDetails shows details of the selected app
func (v *ContainerAppsView) showDetails() {
	app := v.getSelectedApp()
	if app == nil {
		return
	}

	detailView := NewContainerAppDetailView(v.app, app)
	v.app.GetPages().AddPage("detail", detailView.GetPrimitive(), true, true)
}

// deleteSelected deletes the selected app
func (v *ContainerAppsView) deleteSelected() {
	app := v.getSelectedApp()
	if app == nil {
		return
	}

	message := fmt.Sprintf("Are you sure you want to delete container app '%s'?", app.Name)
	v.app.ShowConfirm(message, func() {
		go v.performDelete(app)
	})
}

// performDelete performs the actual deletion
func (v *ContainerAppsView) performDelete(app *model.ContainerApp) {
	v.app.SetStatus(fmt.Sprintf("[yellow]Deleting %s...[-]", app.Name))

	client := v.app.GetAzureClient()
	ctx, cancel := context.WithTimeout(v.app.GetContext(), 5*time.Minute)
	defer cancel()

	if err := client.DeleteContainerApp(ctx, app.ResourceGroup, app.Name); err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to delete: %v", err))
		return
	}

	v.app.ShowInfo("Success", fmt.Sprintf("Container app '%s' deleted successfully", app.Name))
	v.refresh()
}

// restartSelected restarts the selected app
func (v *ContainerAppsView) restartSelected() {
	app := v.getSelectedApp()
	if app == nil {
		return
	}

	go v.performRestart(app)
}

// performRestart performs the actual restart
func (v *ContainerAppsView) performRestart(app *model.ContainerApp) {
	v.app.SetStatus(fmt.Sprintf("[yellow]Restarting %s...[-]", app.Name))

	client := v.app.GetAzureClient()
	ctx, cancel := context.WithTimeout(v.app.GetContext(), 2*time.Minute)
	defer cancel()

	if err := client.RestartContainerApp(ctx, app.ResourceGroup, app.Name); err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to restart: %v", err))
		return
	}

	v.app.ShowInfo("Success", fmt.Sprintf("Container app '%s' restarted successfully", app.Name))
	v.refresh()
}

// stopSelected stops the selected app
func (v *ContainerAppsView) stopSelected() {
	app := v.getSelectedApp()
	if app == nil {
		return
	}

	go v.performStop(app)
}

// performStop performs the actual stop
func (v *ContainerAppsView) performStop(app *model.ContainerApp) {
	v.app.SetStatus(fmt.Sprintf("[yellow]Stopping %s...[-]", app.Name))

	client := v.app.GetAzureClient()
	ctx, cancel := context.WithTimeout(v.app.GetContext(), 2*time.Minute)
	defer cancel()

	if err := client.StopContainerApp(ctx, app.ResourceGroup, app.Name); err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to stop: %v", err))
		return
	}

	v.app.ShowInfo("Success", fmt.Sprintf("Container app '%s' stopped successfully", app.Name))
	v.refresh()
}

// showRevisions shows revisions and replicas for the selected app
func (v *ContainerAppsView) showRevisions() {
	app := v.getSelectedApp()
	if app == nil {
		return
	}

	revisionsReplicasView := NewRevisionsReplicasView(v.app, app)
	v.app.GetPages().AddPage("revisions_replicas", revisionsReplicasView.GetPrimitive(), true, true)
}

// showSubscriptions shows the subscription selector
func (v *ContainerAppsView) showSubscriptions() {
	subscriptionsView := NewSubscriptionsView(v.app, v.refresh)
	v.app.GetPages().AddPage("subscriptions", subscriptionsView.GetPrimitive(), true, true)
}

// startFilter starts the filter mode
func (v *ContainerAppsView) startFilter() {
	// TODO: Implement filter input
	v.app.ShowInfo("Filter", "Filter mode coming soon! Use / to activate.")
}

// showHelp shows the help dialog
func (v *ContainerAppsView) showHelp() {
	helpText := `Container Apps View - Keybindings:

  Navigation:
    ↑/↓         Navigate up/down
    Enter       Show revisions
    Esc/q       Clear filter / Go back / Close dialogs

  Actions:
    r           Refresh list
    d           Delete container app (disabled)
    i           Show info/details
    c           Change subscription
    /           Filter (coming soon)
    Ctrl+R      Restart container app
    Ctrl+S      Stop container app

  General:
    ?           Show this help
    q           Quit application
    Esc         Close any dialog

  Log Navigation Flow:
    Container App → Revisions/Replicas → Containers → Logs

Note: Press Esc or q to close this help dialog`

	v.app.ShowHelp("Help", helpText)
}

// GetPrimitive returns the primitive for this view
func (v *ContainerAppsView) GetPrimitive() tview.Primitive {
	return v.flex
}

// truncate truncates a string to a maximum length
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
