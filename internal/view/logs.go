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

// LogsView displays logs for a container app
type LogsView struct {
	app           *app.App
	containerApp  *model.ContainerApp
	revisionName  string
	replicaName   string
	containerName string
	textView      *tview.TextView
	flex          *tview.Flex
	ctx           context.Context
	cancel        context.CancelFunc
	autoScroll    bool
}

// NewLogsView creates a new logs view
func NewLogsView(a *app.App, containerApp *model.ContainerApp, revisionName, replicaName, containerName string) *LogsView {
	ctx, cancel := context.WithCancel(a.GetContext())

	v := &LogsView{
		app:           a,
		containerApp:  containerApp,
		revisionName:  revisionName,
		replicaName:   replicaName,
		containerName: containerName,
		textView:      tview.NewTextView(),
		flex:          tview.NewFlex(),
		ctx:           ctx,
		cancel:        cancel,
		autoScroll:    true,
	}

	v.setupTextView()
	v.setupLayout()

	return v
}

// setupTextView configures the text view
func (v *LogsView) setupTextView() {
	v.textView.
		SetDynamicColors(true).
		SetScrollable(true).
		SetChangedFunc(func() {
			if v.autoScroll {
				v.textView.ScrollToEnd()
			}
		})

	title := fmt.Sprintf(" Logs: %s / %s / %s ", v.containerApp.Name, v.revisionName, v.containerName)
	if v.containerName == "" {
		title = fmt.Sprintf(" Logs: %s ", v.containerApp.Name)
	}

	v.textView.SetBorder(true).
		SetTitle(title).
		SetBorderColor(tcell.ColorDarkCyan)

	// Set up key bindings
	v.textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		// If a dialog is open, don't process input here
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
			case 'a':
				v.autoScroll = !v.autoScroll
				if v.autoScroll {
					v.app.SetStatus("[green]Auto-scroll enabled[-]")
				} else {
					v.app.SetStatus("[yellow]Auto-scroll disabled[-]")
				}
				return nil
			case 'c':
				v.textView.Clear()
				v.appendLog("[yellow]Logs cleared[-]")
				return nil
			case 'r':
				v.textView.Clear()
				v.appendLog("[yellow]Refreshing logs...[-]")
				go v.startLogStreaming()
				return nil
			case '?':
				v.showHelp()
				return nil
			}
		}
		return event
	})
}

// setupLayout creates the flex layout
func (v *LogsView) setupLayout() {
	v.flex.SetDirection(tview.FlexRow).
		AddItem(v.textView, 0, 1, true)
}

// startLogStreaming starts streaming logs from Azure
func (v *LogsView) startLogStreaming() {
	logTarget := v.containerApp.Name
	if v.containerName != "" {
		logTarget = fmt.Sprintf("%s / %s / %s", v.containerApp.Name, v.revisionName, v.containerName)
	}
	v.appendLog(fmt.Sprintf("[cyan]Starting log stream for %s...[-]", logTarget))

	client := v.app.GetAzureClient()
	if client == nil {
		v.appendLog("[red]Error: Azure client not initialized[-]")
		return
	}

	// Stream logs using the view's context
	go func() {
		logChan, errChan := client.StreamContainerAppLogs(
			v.ctx,
			v.containerApp.ResourceGroup,
			v.containerApp.Name,
			v.revisionName,
			v.replicaName,
			v.containerName,
		)

		for {
			select {
			case <-v.ctx.Done():
				return
			case err, ok := <-errChan:
				if !ok {
					return
				}
				if err != nil {
					v.appendLog(fmt.Sprintf("[red]Error streaming logs: %v[-]", err))
				}
				return
			case logLine, ok := <-logChan:
				if !ok {
					v.appendLog("[yellow]Log stream ended[-]")
					return
				}
				v.appendLog(logLine)
			}
		}
	}()
}

// appendLog appends a log line to the text view
func (v *LogsView) appendLog(line string) {
	v.app.GetTViewApp().QueueUpdateDraw(func() {
		// Add timestamp if the line doesn't already have one
		if !strings.Contains(line, "[") || !strings.Contains(line, "]") {
			timestamp := time.Now().Format("15:04:05")
			line = fmt.Sprintf("[gray]%s[-] %s", timestamp, line)
		}
		fmt.Fprintln(v.textView, line)
	})
}

// showHelp shows the help dialog for the logs view
func (v *LogsView) showHelp() {
	helpText := `Logs View - Keybindings:

  Navigation:
    ↑/↓         Scroll up/down
    PgUp/PgDn   Page up/down
    Home/End    Go to top/bottom

  Actions:
    a           Toggle auto-scroll
    c           Clear logs
    r           Refresh log stream
    q/Esc       Close logs view

  General:
    ?           Show this help

Note: Press Esc or q to close this help dialog`

	v.app.ShowHelp("Logs Help", helpText)
}

// close closes the logs view and stops streaming
func (v *LogsView) close() {
	v.cancel()
	v.app.GetPages().RemovePage("logs")
}

// Start begins log streaming (call after adding to pages)
func (v *LogsView) Start() {
	go func() {
		time.Sleep(100 * time.Millisecond)
		v.startLogStreaming()
	}()
}

// GetPrimitive returns the primitive for this view
func (v *LogsView) GetPrimitive() tview.Primitive {
	return v.flex
}
