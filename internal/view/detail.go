package view

import (
	"fmt"
	"strings"

	"github.com/azc/internal/app"
	"github.com/azc/internal/model"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"gopkg.in/yaml.v3"
)

// ContainerAppDetailView displays details of a single container app
type ContainerAppDetailView struct {
	app       *app.App
	textView  *tview.TextView
	flex      *tview.Flex
	container *model.ContainerApp
}

// NewContainerAppDetailView creates a new detail view
func NewContainerAppDetailView(a *app.App, containerApp *model.ContainerApp) *ContainerAppDetailView {
	v := &ContainerAppDetailView{
		app:       a,
		textView:  tview.NewTextView(),
		flex:      tview.NewFlex(),
		container: containerApp,
	}

	v.setupView()
	v.render()

	return v
}

// setupView configures the view
func (v *ContainerAppDetailView) setupView() {
	v.textView.
		SetDynamicColors(true).
		SetScrollable(true).
		SetWordWrap(true)

	v.textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEsc:
			v.app.GetPages().RemovePage("detail")
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case 'q':
				v.app.GetPages().RemovePage("detail")
				return nil
			case 'y':
				v.showYAML()
				return nil
			}
		}
		return event
	})

	title := tview.NewTextView().
		SetText(fmt.Sprintf("[green]Container App Details: %s[-]", v.container.Name)).
		SetDynamicColors(true)

	footer := tview.NewTextView().
		SetText("[yellow]y[-] YAML | [yellow]Esc/q[-] back").
		SetDynamicColors(true)

	v.flex.SetDirection(tview.FlexRow).
		AddItem(title, 1, 0, false).
		AddItem(v.textView, 0, 1, true).
		AddItem(footer, 1, 0, false)
}

// render renders the detail information
func (v *ContainerAppDetailView) render() {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("[yellow]Name:[-] %s\n", v.container.Name))
	sb.WriteString(fmt.Sprintf("[yellow]Resource Group:[-] %s\n", v.container.ResourceGroup))
	sb.WriteString(fmt.Sprintf("[yellow]Location:[-] %s\n", v.container.Location))
	sb.WriteString(fmt.Sprintf("[yellow]Status:[-] %s\n", v.container.Status))
	sb.WriteString("\n")

	sb.WriteString("[green]Ingress Configuration:[-]\n")
	if v.container.IngressEnabled {
		sb.WriteString(fmt.Sprintf("  Enabled: Yes\n"))
		sb.WriteString(fmt.Sprintf("  External: %v\n", v.container.IngressExternal))
		sb.WriteString(fmt.Sprintf("  FQDN: %s\n", v.container.FQDN))
	} else {
		sb.WriteString("  Enabled: No\n")
	}
	sb.WriteString("\n")

	sb.WriteString("[green]Configuration:[-]\n")
	sb.WriteString(fmt.Sprintf("  Revision Mode: %s\n", v.container.RevisionMode))
	sb.WriteString(fmt.Sprintf("  Active Revisions: %d\n", v.container.ActiveRevisions))
	sb.WriteString(fmt.Sprintf("  Environment: %s\n", v.container.EnvironmentName))
	sb.WriteString("\n")

	sb.WriteString("[green]Container:[-]\n")
	sb.WriteString(fmt.Sprintf("  Image: %s\n", v.container.Image))
	sb.WriteString(fmt.Sprintf("  CPU: %s\n", v.container.CPU))
	sb.WriteString(fmt.Sprintf("  Memory: %s\n", v.container.Memory))
	sb.WriteString("\n")

	if !v.container.CreatedAt.IsZero() {
		sb.WriteString(fmt.Sprintf("[yellow]Created:[-] %s\n", v.container.CreatedAt.Format("2006-01-02 15:04:05")))
	}

	v.textView.SetText(sb.String())
}

// showYAML shows the YAML representation
func (v *ContainerAppDetailView) showYAML() {
	if v.container.Raw == nil {
		v.app.ShowError("Raw resource data not available")
		return
	}

	data, err := yaml.Marshal(v.container.Raw)
	if err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to marshal YAML: %v", err))
		return
	}

	yamlView := tview.NewTextView().
		SetText(string(data)).
		SetDynamicColors(false).
		SetScrollable(true)

	yamlView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc || event.Rune() == 'q' {
			v.app.GetPages().RemovePage("yaml")
			return nil
		}
		return event
	})

	yamlFlex := tview.NewFlex().SetDirection(tview.FlexRow)
	title := tview.NewTextView().
		SetText(fmt.Sprintf("[green]YAML: %s[-]", v.container.Name)).
		SetDynamicColors(true)
	footer := tview.NewTextView().
		SetText("[yellow]Esc/q[-] back").
		SetDynamicColors(true)

	yamlFlex.AddItem(title, 1, 0, false).
		AddItem(yamlView, 0, 1, true).
		AddItem(footer, 1, 0, false)

	v.app.GetPages().AddPage("yaml", yamlFlex, true, true)
}

// GetPrimitive returns the primitive for this view
func (v *ContainerAppDetailView) GetPrimitive() tview.Primitive {
	return v.flex
}
