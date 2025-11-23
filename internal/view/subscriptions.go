package view

import (
	"context"
	"fmt"
	"time"

	"github.com/azc/internal/app"
	"github.com/azc/internal/azure"
	"github.com/azc/internal/config"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// SubscriptionsView displays a list of Azure subscriptions
type SubscriptionsView struct {
	app           *app.App
	table         *tview.Table
	subscriptions []azure.Subscription
	flex          *tview.Flex
	onSwitch      func() // Callback to trigger after successful switch
}

// NewSubscriptionsView creates a new subscriptions view
func NewSubscriptionsView(a *app.App, onSwitch func()) *SubscriptionsView {
	v := &SubscriptionsView{
		app:      a,
		table:    tview.NewTable(),
		flex:     tview.NewFlex(),
		onSwitch: onSwitch,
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
func (v *SubscriptionsView) setupTable() {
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
			v.selectSubscription()
			return nil
		}
		return event
	})

	// Set up header
	v.renderHeader()
}

// setupLayout creates the flex layout
func (v *SubscriptionsView) setupLayout() {
	title := tview.NewTextView().
		SetText("[green]Azure Subscriptions[-]").
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)

	v.flex.SetDirection(tview.FlexRow).
		AddItem(title, 1, 0, false).
		AddItem(v.table, 0, 1, true)
}

// renderHeader renders the table header
func (v *SubscriptionsView) renderHeader() {
	headers := []string{"", "NAME", "SUBSCRIPTION ID", "TENANT ID"}
	for i, header := range headers {
		cell := tview.NewTableCell(header).
			SetTextColor(tcell.ColorYellow).
			SetAlign(tview.AlignLeft).
			SetSelectable(false).
			SetExpansion(1)
		v.table.SetCell(0, i, cell)
	}
}

// refresh fetches and displays subscriptions
func (v *SubscriptionsView) refresh() {
	v.app.SetStatus("[yellow]Loading subscriptions...[-]")

	client := v.app.GetAzureClient()
	if client == nil {
		v.app.ShowError("Azure client not initialized")
		return
	}

	ctx, cancel := context.WithTimeout(v.app.GetContext(), 30*time.Second)
	defer cancel()

	subscriptions, err := client.ListSubscriptions(ctx)
	if err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to list subscriptions: %v", err))
		return
	}

	v.subscriptions = subscriptions
	v.renderSubscriptions()

	status := fmt.Sprintf("[green]✓[-] Loaded %d subscriptions | [yellow]Enter[-] select | [yellow]q[-] back", len(subscriptions))
	v.app.SetStatus(status)
}

// renderSubscriptions renders the subscriptions in the table
func (v *SubscriptionsView) renderSubscriptions() {
	v.app.GetTViewApp().QueueUpdateDraw(func() {
		// Clear existing rows (keep header)
		for i := v.table.GetRowCount() - 1; i > 0; i-- {
			v.table.RemoveRow(i)
		}

		// Add rows
		for i, sub := range v.subscriptions {
			row := i + 1

			// Default indicator
			defaultIndicator := ""
			if sub.IsDefault {
				defaultIndicator = "✓"
			}

			defaultCell := tview.NewTableCell(defaultIndicator).
				SetTextColor(tcell.ColorGreen).
				SetAlign(tview.AlignLeft).
				SetExpansion(0)
			v.table.SetCell(row, 0, defaultCell)

			// Name
			nameColor := tcell.ColorWhite
			if sub.IsDefault {
				nameColor = tcell.ColorGreen
			}
			nameCell := tview.NewTableCell(sub.Name).
				SetTextColor(nameColor).
				SetAlign(tview.AlignLeft).
				SetExpansion(2)
			v.table.SetCell(row, 1, nameCell)

			// Subscription ID
			idCell := tview.NewTableCell(sub.ID).
				SetTextColor(tcell.ColorDarkCyan).
				SetAlign(tview.AlignLeft).
				SetExpansion(2)
			v.table.SetCell(row, 2, idCell)

			// Tenant ID
			tenantCell := tview.NewTableCell(sub.TenantID).
				SetTextColor(tcell.ColorYellow).
				SetAlign(tview.AlignLeft).
				SetExpansion(2)
			v.table.SetCell(row, 3, tenantCell)
		}

		if len(v.subscriptions) > 0 {
			v.table.Select(1, 0)
		}
	})
}

// selectSubscription selects a subscription and switches to it
func (v *SubscriptionsView) selectSubscription() {
	row, _ := v.table.GetSelection()
	if row <= 0 || row > len(v.subscriptions) {
		return
	}

	subscription := v.subscriptions[row-1]

	message := fmt.Sprintf("Switch to subscription '%s'?", subscription.Name)
	v.app.ShowConfirm(message, func() {
		go v.performSwitch(subscription)
	})
}

// performSwitch switches to the selected subscription
func (v *SubscriptionsView) performSwitch(sub azure.Subscription) {
	v.app.SetStatus(fmt.Sprintf("[yellow]Switching to %s...[-]", sub.Name))

	// Update the config with the new subscription
	cfg := v.app.GetConfig()

	// Create or update the context
	contextName := sub.Name
	ctx := config.Context{
		Name:           contextName,
		SubscriptionID: sub.ID,
		ResourceGroup:  "", // No specific resource group, will list from all
	}
	cfg.AddContext(ctx)

	// Switch to the new context
	if err := cfg.SetCurrentContext(contextName); err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to switch context: %v", err))
		return
	}

	// Save the config
	if err := cfg.Save(); err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to save config: %v", err))
		return
	}

	// Switch Azure CLI to use the new subscription
	azCtx, cancel := context.WithTimeout(v.app.GetContext(), 30*time.Second)
	defer cancel()

	client := v.app.GetAzureClient()
	if client != nil {
		if err := client.SetAzureCliSubscription(azCtx, sub.ID); err != nil {
			v.app.ShowError(fmt.Sprintf("Failed to switch Azure CLI subscription: %v", err))
			return
		}
	}

	// Initialize Azure client with the new subscription
	if err := v.app.SwitchContext(contextName); err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to initialize Azure client: %v", err))
		return
	}

	v.app.ShowInfo("Success", fmt.Sprintf("Switched to subscription '%s'", sub.Name))

	// Trigger the refresh callback if provided
	if v.onSwitch != nil {
		go v.onSwitch()
	}

	v.close()
}

// showHelp shows the help dialog
func (v *SubscriptionsView) showHelp() {
	helpText := `Subscriptions View - Keybindings:

  Navigation:
    ↑/↓         Navigate up/down
    Enter       Select subscription
    Esc/q       Go back

  Actions:
    r           Refresh list

  General:
    ?           Show this help

Note: The checkmark (✓) indicates the current subscription`

	v.app.ShowHelp("Subscriptions Help", helpText)
}

// close closes the subscriptions view
func (v *SubscriptionsView) close() {
	v.app.GetPages().RemovePage("subscriptions")
}

// GetPrimitive returns the primitive for this view
func (v *SubscriptionsView) GetPrimitive() tview.Primitive {
	return v.flex
}
