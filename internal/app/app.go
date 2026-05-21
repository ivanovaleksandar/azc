package app

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/azc/internal/azure"
	"github.com/azc/internal/config"
	"github.com/azc/internal/model"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// App represents the main application state
type App struct {
	ctx              context.Context
	cancel           context.CancelFunc
	tviewApp         *tview.Application
	pages            *tview.Pages
	config           *config.Config
	azureClient      *azure.Client
	quotaTracker     *model.QuotaTracker
	mu               sync.RWMutex
	currentView      string
	statusBar        *tview.TextView
	mainFlex         *tview.Flex
	dialogOpen       bool
	statusUpdateLock sync.Mutex
}

// New creates a new application instance
func New() (*App, error) {
	ctx, cancel := context.WithCancel(context.Background())

	cfg, err := config.Load()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	fmt.Fprintf(os.Stderr, "[INIT] Creating app...\n")

	app := &App{
		ctx:          ctx,
		cancel:       cancel,
		tviewApp:     tview.NewApplication(),
		pages:        tview.NewPages(),
		config:       cfg,
		quotaTracker: model.NewQuotaTracker(),
	}

	fmt.Fprintf(os.Stderr, "[INIT] App created, initializing Azure client...\n")

	// Initialize Azure client if we have a current context
	if currentCtx := cfg.GetCurrentContext(); currentCtx != nil {
		if err := app.initAzureClient(currentCtx.SubscriptionID); err != nil {
			return nil, fmt.Errorf("failed to initialize Azure client: %w", err)
		}
		fmt.Fprintf(os.Stderr, "[INIT] Azure client initialized\n")
	} else {
		fmt.Fprintf(os.Stderr, "[INIT] No current context found\n")
	}

	fmt.Fprintf(os.Stderr, "[INIT] Setting up UI...\n")
	app.setupUI()
	fmt.Fprintf(os.Stderr, "[INIT] UI setup complete\n")

	return app, nil
}

// initAzureClient initializes the Azure client with a subscription ID
func (a *App) initAzureClient(subscriptionID string) error {
	client, err := azure.NewClient(subscriptionID)
	if err != nil {
		return err
	}

	// Set rate limit callback to update quota tracker
	client.SetRateLimitCallback(func(subID string, info *model.RateLimitInfo) {
		if os.Getenv("AZC_DEBUG") != "" {
			fmt.Fprintf(os.Stderr, "[APP] Callback invoked: subID=%s, reads=%d, writes=%d\n",
				subID, info.SubscriptionReads, info.SubscriptionWrites)
		}
		a.quotaTracker.Update(subID, info)
		if os.Getenv("AZC_DEBUG") != "" {
			fmt.Fprintf(os.Stderr, "[APP] Quota tracker updated, calling updateStatusBar\n")
		}
		a.updateStatusBar()
		if os.Getenv("AZC_DEBUG") != "" {
			fmt.Fprintf(os.Stderr, "[APP] updateStatusBar completed\n")
		}
	})

	a.mu.Lock()
	a.azureClient = client
	a.mu.Unlock()

	return nil
}

// setupUI sets up the main UI structure
func (a *App) setupUI() {
	// Create status bar with initial quota info
	initialStatus := a.getStatusText()
	a.statusBar = tview.NewTextView().
		SetDynamicColors(true).
		SetWrap(false).
		SetTextAlign(tview.AlignLeft).
		SetText(initialStatus)

	// Create main flex layout
	a.mainFlex = tview.NewFlex().
		SetDirection(tview.FlexRow)

	// Add pages to the main flex (will be filled by views)
	a.mainFlex.AddItem(a.pages, 0, 1, true)

	// Add status bar at the bottom
	a.mainFlex.AddItem(a.statusBar, 1, 0, false)

	a.tviewApp.SetRoot(a.mainFlex, true)
}

// Run starts the application
func (a *App) Run() error {
	// Check if we have a context configured
	if a.config.GetCurrentContext() == nil {
		return fmt.Errorf("no Azure context configured. Please run 'azc context add' first")
	}

	return a.tviewApp.Run()
}

// Stop stops the application
func (a *App) Stop() {
	a.cancel()
	a.tviewApp.Stop()
}

// GetContext returns the application context
func (a *App) GetContext() context.Context {
	return a.ctx
}

// GetConfig returns the application configuration
func (a *App) GetConfig() *config.Config {
	return a.config
}

// GetAzureClient returns the Azure client
func (a *App) GetAzureClient() *azure.Client {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.azureClient
}

// GetTViewApp returns the tview application
func (a *App) GetTViewApp() *tview.Application {
	return a.tviewApp
}

// GetPages returns the pages primitive
func (a *App) GetPages() *tview.Pages {
	return a.pages
}

// SetStatus updates the status bar text
func (a *App) SetStatus(text string) {
	a.statusUpdateLock.Lock()
	defer a.statusUpdateLock.Unlock()

	a.tviewApp.QueueUpdateDraw(func() {
		a.statusBar.SetText(text)
	})
}

// getStatusText returns the status bar text with quota information
func (a *App) getStatusText() string {
	a.mu.RLock()
	client := a.azureClient
	a.mu.RUnlock()

	if client == nil {
		if os.Getenv("AZC_DEBUG") != "" {
			fmt.Fprintf(os.Stderr, "[APP] getStatusText: client is nil\n")
		}
		return "[yellow]azc[-] - Azure Container Apps CLI | [green]?[-] help | [green]q[-] quit"
	}

	subscriptionID := client.GetSubscriptionID()
	quotaInfo, ok := a.quotaTracker.Get(subscriptionID)

	if os.Getenv("AZC_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "[APP] getStatusText: subID=%s, found=%v, quotaInfo=%+v\n",
			subscriptionID, ok, quotaInfo)
	}

	if ok && quotaInfo != nil {
		statusText := fmt.Sprintf("[yellow]azc[-] - Azure Container Apps CLI | %s | [green]?[-] help | [green]q[-] quit",
			quotaInfo.FormatShort())
		if os.Getenv("AZC_DEBUG") != "" {
			fmt.Fprintf(os.Stderr, "[APP] getStatusText: returning with quota: %s\n", statusText)
		}
		return statusText
	}
	if os.Getenv("AZC_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "[APP] getStatusText: returning N/A\n")
	}
	return "[yellow]azc[-] - Azure Container Apps CLI | [gray]Quota: N/A[-] | [green]?[-] help | [green]q[-] quit"
}

// updateStatusBar updates the status bar with quota information
func (a *App) updateStatusBar() {
	a.SetStatus(a.getStatusText())
}

// SwitchToView switches to a different view
func (a *App) SwitchToView(viewName string) {
	a.mu.Lock()
	a.currentView = viewName
	a.mu.Unlock()

	a.tviewApp.QueueUpdateDraw(func() {
		a.pages.SwitchToPage(viewName)
	})
}

// GetCurrentView returns the current view name
func (a *App) GetCurrentView() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.currentView
}

// IsDialogOpen returns true if a dialog is currently displayed
func (a *App) IsDialogOpen() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.dialogOpen
}

// SwitchContext switches to a different Azure context
func (a *App) SwitchContext(contextName string) error {
	if err := a.config.SetCurrentContext(contextName); err != nil {
		return err
	}

	currentCtx := a.config.GetCurrentContext()
	if currentCtx == nil {
		return fmt.Errorf("context not found")
	}

	return a.initAzureClient(currentCtx.SubscriptionID)
}

// ShowError displays an error modal
func (a *App) ShowError(message string) {
	modal := tview.NewModal().
		SetText(fmt.Sprintf("Error: %s\n\nPress Enter to close", message)).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			a.mu.Lock()
			a.dialogOpen = false
			a.mu.Unlock()
			a.pages.RemovePage("error")
		})

	// Set colors for the modal
	modal.SetBackgroundColor(tcell.ColorDefault)
	modal.SetTextColor(tcell.ColorWhite)
	modal.SetButtonBackgroundColor(tcell.ColorDarkRed)
	modal.SetButtonTextColor(tcell.ColorWhite)
	modal.SetBorderColor(tcell.ColorRed)

	a.mu.Lock()
	a.dialogOpen = true
	a.mu.Unlock()

	a.pages.AddPage("error", modal, true, true)
}

// ShowInfo displays an info modal
func (a *App) ShowInfo(title, message string) {
	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			a.mu.Lock()
			a.dialogOpen = false
			a.mu.Unlock()
			a.pages.RemovePage("info")
		})

	// Set better colors for the modal
	modal.SetBackgroundColor(tcell.ColorDefault)
	modal.SetTextColor(tcell.ColorWhite)
	modal.SetButtonBackgroundColor(tcell.ColorDarkCyan)
	modal.SetButtonTextColor(tcell.ColorWhite)
	modal.SetBorderColor(tcell.ColorGreen)

	a.mu.Lock()
	a.dialogOpen = true
	a.mu.Unlock()

	a.pages.AddPage("info", modal, true, true)
}

// ShowConfirm displays a confirmation modal
func (a *App) ShowConfirm(message string, onConfirm func()) {
	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"Yes", "No"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			a.mu.Lock()
			a.dialogOpen = false
			a.mu.Unlock()
			a.pages.RemovePage("confirm")
			if buttonIndex == 0 && onConfirm != nil {
				onConfirm()
			}
		})

	// Set colors for the modal
	modal.SetBackgroundColor(tcell.ColorDefault)
	modal.SetTextColor(tcell.ColorWhite)
	modal.SetButtonBackgroundColor(tcell.ColorDarkCyan)
	modal.SetButtonTextColor(tcell.ColorWhite)
	modal.SetBorderColor(tcell.ColorYellow)

	a.mu.Lock()
	a.dialogOpen = true
	a.mu.Unlock()

	a.pages.AddPage("confirm", modal, true, true)
}

// ShowHelp displays a help dialog with left-aligned text
func (a *App) ShowHelp(title, helpText string) {
	// Create text view with left-aligned content
	textView := tview.NewTextView().
		SetText(helpText).
		SetTextAlign(tview.AlignLeft).
		SetTextColor(tcell.ColorWhite).
		SetDynamicColors(true).
		SetScrollable(true)

	textView.SetBorder(true).
		SetTitle(" " + title + " ").
		SetBorderColor(tcell.ColorGreen).
		SetBackgroundColor(tcell.ColorDefault)

	// Create a flex container to center the text view
	flex := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(textView, 0, 3, true).
			AddItem(nil, 0, 1, false), 0, 3, true).
		AddItem(nil, 0, 1, false)

	flex.SetBackgroundColor(tcell.ColorDefault)

	// Handle input to close dialog
	textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'q' || event.Rune() == '?' || event.Key() == tcell.KeyEsc || event.Key() == tcell.KeyEnter {
			a.mu.Lock()
			a.dialogOpen = false
			a.mu.Unlock()
			a.pages.RemovePage("help")
			return nil
		}
		return event
	})

	a.mu.Lock()
	a.dialogOpen = true
	a.mu.Unlock()

	a.pages.AddPage("help", flex, true, true)
}
